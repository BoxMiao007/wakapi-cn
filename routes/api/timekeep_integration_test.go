package api

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/middlewares"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/repositories"
	"github.com/muety/wakapi/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTimekeepIntegrationEndToEnd feeds two concurrently running programs through the
// Timekeep integration endpoint and verifies that each program accumulates its own
// wall-clock duration, that the total is the sum of both, and that the summary of the
// resulting integration data space exposes the per-program (per-entity) breakdown.
func TestTimekeepIntegrationEndToEnd(t *testing.T) {
	cfg := config.Empty()
	cfg.Db.Dialect = config.SQLDialectSqlite
	cfg.App.HeartbeatMaxAge = "168h"
	config.Set(cfg)

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "wakapi_timekeep_e2e.db")), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.User{}, &models.Heartbeat{}, &models.Duration{}, &models.LanguageMapping{}))
	t.Cleanup(func() {
		if sqlDb, err := db.DB(); err == nil {
			_ = sqlDb.Close()
		}
	})

	const apiKey = "timekeep-key"
	user := &models.User{ID: "timekeep-sub", ParentID: "main-user", ApiKey: apiKey, Location: "UTC"}
	require.NoError(t, db.Create(user).Error)

	userRepository := repositories.NewUserRepository(db)
	heartbeatRepository := repositories.NewHeartbeatRepository(db)
	durationRepository := repositories.NewDurationRepository(db)
	languageMappingRepository := repositories.NewLanguageMappingRepository(db)

	keyValueService := services.NewKeyValueService(repositories.NewKeyValueRepository(db))
	languageMappingService := services.NewLanguageMappingService(languageMappingRepository)
	userService := services.NewUserService(keyValueService, nil, nil, userRepository)
	heartbeatService := services.NewHeartbeatService(heartbeatRepository, languageMappingService)

	handler := NewTimekeepApiHandler(userService, heartbeatService, languageMappingService)
	router := chi.NewRouter()
	router.Use(middlewares.NewSharedDataMiddleware())
	apiRouter := chi.NewRouter()
	router.Mount("/api", apiRouter)
	handler.RegisterRoutes(apiRouter)

	// Two programs report alternately, once a minute. All timestamps stay within the current
	// (UTC) hour, so they never cross a day boundary and are accepted by the timeliness check.
	base := time.Now().UTC().Truncate(time.Hour)
	for i := 0; i < 6; i++ {
		entity := "program-a"
		if i%2 == 1 {
			entity = "program-b"
		}
		at := base.Add(time.Duration(i) * time.Minute)

		body := fmt.Sprintf(
			`{"entity":%q,"type":"app","category":"Timekeep","project":"Timekeep","branch":"Timekeep","language":"Timekeep","time":%d,"is_write":false,"machine":"test-pc"}`,
			entity, at.Unix(),
		)
		req := httptest.NewRequest(http.MethodPost, "/api/integrations/timekeep/heartbeat", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(apiKey)))

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	}

	// the data space must have been switched to integration mode and persisted
	persistedUser, err := userRepository.FindOne(models.User{ID: user.ID})
	require.NoError(t, err)
	require.True(t, persistedUser.IntegrationMode)

	// construct the duration service only after all heartbeats were ingested, so that no
	// background regeneration races with the assertions below
	durationService := services.NewDurationService(durationRepository, heartbeatService, userService, languageMappingService)

	from, to := base.Add(-1*time.Minute), base.Add(10*time.Minute)
	durations, err := durationService.Get(from, to, persistedUser, nil, nil, true)
	require.NoError(t, err)

	require.Len(t, durations, 2)
	timeByEntity := make(map[string]time.Duration)
	var total time.Duration
	for _, d := range durations {
		timeByEntity[d.Entity] += d.Duration
		total += d.Duration
	}
	// both programs were active for five minutes (three heartbeats each, two minutes apart in their own stream)
	assert.Equal(t, 4*time.Minute, timeByEntity["program-a"])
	assert.Equal(t, 4*time.Minute, timeByEntity["program-b"])
	// total is the sum of per-program durations, not the elapsed wall-clock range
	assert.Equal(t, 8*time.Minute, total)

	summaryService := services.NewSummaryService(repositories.NewSummaryRepository(db), heartbeatService, durationService, nil, nil)
	summary, err := summaryService.Summarize(from, to, persistedUser, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, 8*time.Minute, summary.TotalTime())
	assert.Equal(t, 4*time.Minute, summary.TotalTimeByKey(models.SummaryEntity, "program-a"))
	assert.Equal(t, 4*time.Minute, summary.TotalTimeByKey(models.SummaryEntity, "program-b"))
}
