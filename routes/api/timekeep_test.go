package api

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/middlewares"
	"github.com/muety/wakapi/mocks"
	"github.com/muety/wakapi/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func setupTimekeepApiTest(t *testing.T, user *models.User, heartbeatService *mocks.HeartbeatServiceMock) (*chi.Mux, *mocks.UserServiceMock) {
	t.Helper()

	cfg := config.Empty()
	cfg.App.HeartbeatMaxAge = "168h"
	config.Set(cfg)

	userService := new(mocks.UserServiceMock)
	router := chi.NewRouter()
	router.Use(middlewares.NewSharedDataMiddleware())
	apiRouter := chi.NewRouter()
	router.Mount("/api", apiRouter)

	NewTimekeepApiHandler(userService, heartbeatService, nil).RegisterRoutes(apiRouter)
	return router, userService
}

func timekeepRequest(method, path, body, apiKey string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(apiKey)))
	return req
}

func testHeartbeatBody(entity string, at time.Time) string {
	return fmt.Sprintf(
		`{"entity":%q,"type":"app","category":"Timekeep","project":"Timekeep","branch":"Timekeep","language":"Timekeep","time":%d,"is_write":false}`,
		entity, at.Unix(),
	)
}

func TestTimekeepHandler_RequiresAuthentication(t *testing.T) {
	heartbeatService := new(mocks.HeartbeatServiceMock)
	router, userService := setupTimekeepApiTest(t, &models.User{ID: "sub-1"}, heartbeatService)

	req := httptest.NewRequest(http.MethodPost, "/api/integrations/timekeep/heartbeat", strings.NewReader(testHeartbeatBody("notepad.exe", time.Now())))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	userService.AssertNotCalled(t, "Update", mock.Anything)
	heartbeatService.AssertNotCalled(t, "InsertBatch", mock.Anything)
}

func TestTimekeepHandler_MarksIntegrationModeAndStoresHeartbeat(t *testing.T) {
	subUser := &models.User{ID: "sub-1", ParentID: "main-user", ApiKey: "timekeep-key", Location: "UTC", HasData: true}
	heartbeatService := new(mocks.HeartbeatServiceMock)
	router, userService := setupTimekeepApiTest(t, subUser, heartbeatService)

	userService.On("GetUserByKey", "timekeep-key", true).Return(subUser, nil)
	// marking the data space as integration mode has to be persisted exactly once
	userService.On("Update", subUser).Return(subUser, nil).Once()
	heartbeatService.On("InsertBatch", mock.MatchedBy(func(heartbeats []*models.Heartbeat) bool {
		return len(heartbeats) == 1 &&
			heartbeats[0].Entity == "notepad.exe" &&
			heartbeats[0].UserID == subUser.ID && // heartbeat belongs to the authenticated sub-user, not its owner
			heartbeats[0].User == subUser
	})).Return(nil).Once()

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, timekeepRequest(http.MethodPost, "/api/integrations/timekeep/heartbeat", testHeartbeatBody("notepad.exe", time.Now()), "timekeep-key"))

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.True(t, subUser.IntegrationMode)
	userService.AssertExpectations(t)
	heartbeatService.AssertExpectations(t)
}

func TestTimekeepHandler_DoesNotReMarkExistingIntegrationDataSpace(t *testing.T) {
	subUser := &models.User{ID: "sub-1", ParentID: "main-user", ApiKey: "timekeep-key", Location: "UTC", HasData: true, IntegrationMode: true}
	heartbeatService := new(mocks.HeartbeatServiceMock)
	router, userService := setupTimekeepApiTest(t, subUser, heartbeatService)

	userService.On("GetUserByKey", "timekeep-key", true).Return(subUser, nil)
	heartbeatService.On("InsertBatch", mock.Anything).Return(nil).Once()

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, timekeepRequest(http.MethodPost, "/api/integrations/timekeep/heartbeat", testHeartbeatBody("notepad.exe", time.Now()), "timekeep-key"))

	assert.Equal(t, http.StatusCreated, rec.Code)
	userService.AssertNotCalled(t, "Update", mock.Anything)
	heartbeatService.AssertExpectations(t)
}

func TestTimekeepHandler_RejectsInvalidPayloadsWithoutMarkingUser(t *testing.T) {
	testCases := map[string]string{
		"malformed json":            `{"entity":`,
		"empty array":               `[]`,
		"missing entity":            fmt.Sprintf(`{"type":"app","time":%d}`, time.Now().Unix()),
		"whitespace-only entity":    fmt.Sprintf(`{"entity":"  ","type":"app","time":%d}`, time.Now().Unix()),
		"bulk with invalid element": fmt.Sprintf(`[{"entity":"notepad.exe","time":%d},null]`, time.Now().Unix()),
		"single empty json object":  `{}`,
	}

	for name, body := range testCases {
		t.Run(name, func(t *testing.T) {
			subUser := &models.User{ID: "sub-1", ParentID: "main-user", ApiKey: "timekeep-key", Location: "UTC"}
			heartbeatService := new(mocks.HeartbeatServiceMock)
			router, userService := setupTimekeepApiTest(t, subUser, heartbeatService)

			userService.On("GetUserByKey", "timekeep-key", true).Return(subUser, nil)

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, timekeepRequest(http.MethodPost, "/api/integrations/timekeep/heartbeat", body, "timekeep-key"))

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.False(t, subUser.IntegrationMode, "invalid payloads must not switch the data space to integration mode")
			userService.AssertNotCalled(t, "Update", mock.Anything)
			heartbeatService.AssertNotCalled(t, "InsertBatch", mock.Anything)
		})
	}
}

func TestTimekeepHandler_NormalHeartbeatEndpointIsUnaffected(t *testing.T) {
	// regression: the regular heartbeat endpoint must neither mark the user as an integration
	// data space nor change any other behaviour
	regularUser := &models.User{ID: "regular-user", ApiKey: "regular-key", Location: "UTC", HasData: true}
	heartbeatService := new(mocks.HeartbeatServiceMock)

	cfg := config.Empty()
	cfg.App.HeartbeatMaxAge = "168h"
	config.Set(cfg)

	userService := new(mocks.UserServiceMock)
	router := chi.NewRouter()
	router.Use(middlewares.NewSharedDataMiddleware())
	apiRouter := chi.NewRouter()
	router.Mount("/api", apiRouter)
	NewHeartbeatApiHandler(userService, heartbeatService, nil).RegisterRoutes(apiRouter)

	userService.On("GetUserByKey", "regular-key", true).Return(regularUser, nil)
	heartbeatService.On("InsertBatch", mock.MatchedBy(func(heartbeats []*models.Heartbeat) bool {
		return len(heartbeats) == 1 && heartbeats[0].UserID == regularUser.ID
	})).Return(nil).Once()

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, timekeepRequest(http.MethodPost, "/api/heartbeat", testHeartbeatBody("notepad.exe", time.Now()), "regular-key"))

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.False(t, regularUser.IntegrationMode)
	userService.AssertNotCalled(t, "Update", mock.Anything)
	heartbeatService.AssertExpectations(t)
}

func TestTimekeepHandler_RejectsHeartbeatWithoutTime(t *testing.T) {
	subUser := &models.User{ID: "sub-1", ParentID: "main-user", ApiKey: "timekeep-key", Location: "UTC", HasData: true}
	heartbeatService := new(mocks.HeartbeatServiceMock)
	router, userService := setupTimekeepApiTest(t, subUser, heartbeatService)

	userService.On("GetUserByKey", "timekeep-key", true).Return(subUser, nil)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, timekeepRequest(http.MethodPost, "/api/integrations/timekeep/heartbeat", `{"entity":"notepad.exe"}`, "timekeep-key"))

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "invalid heartbeat object")
	assert.False(t, subUser.IntegrationMode)
	userService.AssertNotCalled(t, "Update", mock.Anything)
	heartbeatService.AssertNotCalled(t, "InsertBatch", mock.Anything)
}
