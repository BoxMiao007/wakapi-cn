package services

import (
	"testing"
	"time"

	"github.com/muety/wakapi/mocks"
	"github.com/muety/wakapi/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// summaryTestDurations are already aggregated per entity, as the duration service returns
// them for integration data spaces: two programs, each four minutes of wall-clock time.
func summaryTestDurations(base time.Time) models.Durations {
	return models.Durations{
		{
			UserID:        "timekeep",
			Entity:        "program-a",
			Project:       "Timekeep",
			Language:      "Timekeep",
			Category:      "Timekeep",
			Time:          models.CustomTime(base),
			Duration:      4 * time.Minute,
			NumHeartbeats: 3,
		},
		{
			UserID:        "timekeep",
			Entity:        "program-b",
			Project:       "Timekeep",
			Language:      "Timekeep",
			Category:      "Timekeep",
			Time:          models.CustomTime(base.Add(1 * time.Minute)),
			Duration:      4 * time.Minute,
			NumHeartbeats: 3,
		},
	}
}

func newTestSummaryServiceWithMockDurationService(durations models.Durations) (*SummaryService, *mocks.DurationServiceMock, *mocks.SummaryRepositoryMock) {
	durationService := new(mocks.DurationServiceMock)
	summaryRepository := new(mocks.SummaryRepositoryMock)
	sut := NewSummaryService(
		summaryRepository,
		new(mocks.HeartbeatServiceMock),
		durationService,
		new(mocks.AliasServiceMock),
		new(mocks.ProjectLabelServiceMock),
	)
	return sut, durationService, summaryRepository
}

func TestSummaryService_IntegrationMode_ExposesPerProgramTotals(t *testing.T) {
	base := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	from, to := base, base.Add(1*time.Hour)
	user := &models.User{ID: "timekeep", IntegrationMode: true}

	sut, durationService, _ := newTestSummaryServiceWithMockDurationService(nil)
	experimentalDurations := summaryTestDurations(base)
	durationService.On("Get", from, to, user, mock.Anything, mock.Anything, false).Return(experimentalDurations, nil)

	summary, err := sut.Summarize(from, to, user, nil, nil)
	require.NoError(t, err)

	// the summary exposes one row per program (entity) for integration data spaces
	assert.Equal(t, 4*time.Minute, summary.TotalTimeByKey(models.SummaryEntity, "program-a"))
	assert.Equal(t, 4*time.Minute, summary.TotalTimeByKey(models.SummaryEntity, "program-b"))
	// the total is the sum of the per-entity durations, also on the project level
	assert.Equal(t, 8*time.Minute, summary.TotalTime())
	assert.Equal(t, 8*time.Minute, summary.TotalTimeByKey(models.SummaryProject, "Timekeep"))
}

func TestSummaryService_NormalMode_DoesNotExposePerProgramTotals(t *testing.T) {
	// regression: normal summaries keep omitting entity items unless project details are requested
	base := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	from, to := base, base.Add(1*time.Hour)
	user := &models.User{ID: "timekeep"} // integration mode disabled

	sut, durationService, _ := newTestSummaryServiceWithMockDurationService(nil)
	durationService.On("Get", from, to, user, mock.Anything, mock.Anything, false).Return(summaryTestDurations(base), nil)

	summary, err := sut.Summarize(from, to, user, nil, nil)
	require.NoError(t, err)

	assert.Empty(t, summary.Entities)
	assert.Zero(t, summary.TotalTimeBy(models.SummaryEntity))
	assert.Equal(t, 8*time.Minute, summary.TotalTime())
}

func TestSummaryService_Retrieve_IntegrationModeRecomputesFromDurations(t *testing.T) {
	base := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	from, to := base, base.Add(1*time.Hour)
	user := &models.User{ID: "timekeep", IntegrationMode: true}

	sut, durationService, summaryRepository := newTestSummaryServiceWithMockDurationService(nil)
	durationService.On("Get", from, to, user, mock.Anything, mock.Anything, false).Return(summaryTestDurations(base), nil)

	summary, err := sut.Retrieve(from, to, user, nil, nil)
	require.NoError(t, err)

	// persisted summaries do not contain per-entity items, so integration data spaces
	// are always recomputed from durations instead of being read from the database
	summaryRepository.AssertNotCalled(t, "GetByUserWithin", mock.Anything, mock.Anything, mock.Anything)
	assert.Equal(t, 4*time.Minute, summary.TotalTimeByKey(models.SummaryEntity, "program-a"))
	assert.Equal(t, 4*time.Minute, summary.TotalTimeByKey(models.SummaryEntity, "program-b"))
	assert.Equal(t, 8*time.Minute, summary.TotalTime())
}
