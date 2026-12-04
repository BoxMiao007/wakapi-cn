package services

import (
	"testing"
	"time"

	"github.com/muety/wakapi/mocks"
	"github.com/muety/wakapi/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// integrationHeartbeats returns two interleaved program (entity) streams. Each program reports
// once per minute: program-a at minute 0, 2 and 4, program-b at minute 1, 3 and 5.
func integrationHeartbeats(base time.Time) []*models.Heartbeat {
	heartbeats := make([]*models.Heartbeat, 0, 6)
	for i := 0; i < 6; i++ {
		entity := "program-a"
		if i%2 == 1 {
			entity = "program-b"
		}
		heartbeats = append(heartbeats, &models.Heartbeat{
			UserID:   "timekeep",
			Entity:   entity,
			Type:     models.HeartbeatTypeApp,
			Category: "Timekeep",
			Project:  "Timekeep",
			Branch:   "Timekeep",
			Language: "Timekeep",
			Time:     models.CustomTime(base.Add(time.Duration(i) * time.Minute)),
		})
	}
	return heartbeats
}

func computeDurationsForTestUser(t *testing.T, user *models.User, heartbeats []*models.Heartbeat) models.Durations {
	t.Helper()

	heartbeatService := new(mocks.HeartbeatServiceMock)
	durationRepository := new(mocks.DurationRepositoryMock)
	userService := new(mocks.UserServiceMock)
	languageMappingService := new(mocks.LanguageMappingServiceMock)
	languageMappingService.On("ResolveByUser", user.ID).Return(map[string]string{}, nil)

	from := heartbeats[0].Time.T().Add(-1 * time.Hour)
	to := heartbeats[len(heartbeats)-1].Time.T().Add(1 * time.Hour)
	heartbeatService.
		On("StreamAllWithinExcludingHeartbeats", from, to, user, models.ExcludeFromDurations).
		Return(streamSlice(heartbeats), nil)

	sut := NewDurationService(durationRepository, heartbeatService, userService, languageMappingService)
	durations, err := sut.Get(from, to, user, nil, nil, true)
	require.NoError(t, err)
	return durations
}

func TestDurationService_IntegrationMode_ComputesDurationPerEntity(t *testing.T) {
	base := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	user := &models.User{ID: "timekeep", Location: "UTC", IntegrationMode: true}

	durations := computeDurationsForTestUser(t, user, integrationHeartbeats(base))

	// two separate programs -> two separate durations, even though no project-details filter was requested
	require.Len(t, durations, 2)

	byEntity := make(map[string]time.Duration)
	numHeartbeats := 0
	for _, d := range durations {
		byEntity[d.Entity] = d.Duration
		numHeartbeats += d.NumHeartbeats
	}
	// each program reported three times, one minute apart -> four minutes of wall-clock time each
	assert.Equal(t, 4*time.Minute, byEntity["program-a"])
	assert.Equal(t, 4*time.Minute, byEntity["program-b"])
	// total time is the sum of all per-entity durations, even though the programs ran concurrently
	assert.Equal(t, 8*time.Minute, byEntity["program-a"]+byEntity["program-b"])
	assert.Equal(t, 6, numHeartbeats)
}

func TestDurationService_NormalMode_KeepsGlobalLatestAlgorithm(t *testing.T) {
	// regression: the very same heartbeats must keep using the global "latest" algorithm
	// for normal users, exactly like before the integration mode was introduced
	base := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	user := &models.User{ID: "timekeep", Location: "UTC"} // integration mode disabled

	durations := computeDurationsForTestUser(t, user, integrationHeartbeats(base))

	// entities are ignored for regular summaries, so all heartbeats end up in one duration,
	// to which each gap is attributed in chronological order (global latest)
	require.Len(t, durations, 1)
	assert.Equal(t, 5*time.Minute, durations[0].Duration)
	assert.Equal(t, 6, durations[0].NumHeartbeats)
}

func TestDurationService_IntegrationMode_KeepsDayBoundaryPerEntity(t *testing.T) {
	user := &models.User{ID: "timekeep", Location: "UTC", IntegrationMode: true}
	day := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	nextDay := day.AddDate(0, 0, 1)

	heartbeats := []*models.Heartbeat{
		newTestAppHeartbeat("program-a", day.Add(23*time.Hour).Add(58*time.Minute)),
		newTestAppHeartbeat("program-b", day.Add(23*time.Hour).Add(58*time.Minute).Add(30*time.Second)),
		newTestAppHeartbeat("program-a", day.Add(23*time.Hour).Add(59*time.Minute)),
		newTestAppHeartbeat("program-b", day.Add(23*time.Hour).Add(59*time.Minute).Add(30*time.Second)),
		newTestAppHeartbeat("program-a", nextDay),
		newTestAppHeartbeat("program-b", nextDay.Add(30*time.Second)),
	}

	durations := computeDurationsForTestUser(t, user, heartbeats)

	// every entity's stream is split at midnight, so each entity contributes one merged
	// duration before midnight and one separate duration for the first heartbeat after midnight
	require.Len(t, durations, 4)

	byEntity := make(map[string]time.Duration)
	for _, d := range durations {
		byEntity[d.Entity] += d.Duration
	}
	assert.Equal(t, 1*time.Minute, byEntity["program-a"])
	assert.Equal(t, 1*time.Minute, byEntity["program-b"])
}

func TestDurationService_IntegrationMode_KeepsTimeoutPerEntity(t *testing.T) {
	user := &models.User{ID: "timekeep", Location: "UTC", IntegrationMode: true, HeartbeatsTimeoutSec: 120}
	base := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

	heartbeats := []*models.Heartbeat{
		newTestAppHeartbeat("program-a", base),
		newTestAppHeartbeat("program-b", base.Add(30*time.Second)),
		newTestAppHeartbeat("program-a", base.Add(1*time.Minute)),
		newTestAppHeartbeat("program-b", base.Add(90*time.Second)),
		newTestAppHeartbeat("program-a", base.Add(4*time.Minute)), // gap of 3 minutes > 2 minute timeout
	}

	durations := computeDurationsForTestUser(t, user, heartbeats)

	// program-a gets split due to the timeout, program-b stays merged
	require.Len(t, durations, 3)
	byEntity := make(map[string]time.Duration)
	countByEntity := make(map[string]int)
	for _, d := range durations {
		byEntity[d.Entity] += d.Duration
		countByEntity[d.Entity]++
	}
	assert.Equal(t, 1*time.Minute, byEntity["program-a"])
	assert.Equal(t, 1*time.Minute, byEntity["program-b"])
	assert.Equal(t, 2, countByEntity["program-a"])
	assert.Equal(t, 1, countByEntity["program-b"])
}

func newTestAppHeartbeat(entity string, at time.Time) *models.Heartbeat {
	return &models.Heartbeat{
		UserID:   "timekeep",
		Entity:   entity,
		Type:     models.HeartbeatTypeApp,
		Category: "Timekeep",
		Project:  "Timekeep",
		Branch:   "Timekeep",
		Language: "Timekeep",
		Time:     models.CustomTime(at),
	}
}
