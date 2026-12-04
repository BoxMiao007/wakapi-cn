package api

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	conf "github.com/muety/wakapi/config"
	"github.com/muety/wakapi/middlewares"
	routeutils "github.com/muety/wakapi/routes/utils"
	"github.com/muety/wakapi/services"
)

// TimekeepApiHandler is the dedicated heartbeat endpoint of the Timekeep integration.
//
// It accepts the very same heartbeat payload as the regular heartbeat API, but marks the
// authenticated user's data space as an integration data space. Durations in such a data
// space are computed per entity (i.e. per program) instead of using one global "latest
// heartbeat" state, so that programs which are running concurrently each accumulate their
// own wall-clock time. The regular /heartbeat endpoint and all normal users are unaffected.
type TimekeepApiHandler struct {
	userSrvc         services.IUserService
	heartbeatHandler *HeartbeatApiHandler
}

func NewTimekeepApiHandler(userService services.IUserService, heartbeatService services.IHeartbeatService, languageMappingService services.ILanguageMappingService) *TimekeepApiHandler {
	return &TimekeepApiHandler{
		userSrvc:         userService,
		heartbeatHandler: NewHeartbeatApiHandler(userService, heartbeatService, languageMappingService),
	}
}

func (h *TimekeepApiHandler) RegisterRoutes(router chi.Router) {
	router.Group(func(r chi.Router) {
		r.Use(middlewares.NewApiAuthenticateMiddleware(h.userSrvc).WithFullAccessOnly(true).Handler)
		r.Post("/integrations/timekeep/heartbeat", h.Post)
	})
}

// @Summary Push a Timekeep integration heartbeat
// @ID post-timekeep-heartbeat
// @Tags heartbeat
// @Accept json
// @Param heartbeat body models.Heartbeat true "A single heartbeat (type=app, entity=program name)"
// @Security ApiKeyAuth
// @Success 201
// @Router /integrations/timekeep/heartbeat [post]
func (h *TimekeepApiHandler) Post(w http.ResponseWriter, r *http.Request) {
	user := middlewares.GetPrincipal(r)
	if user == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// Integration durations are attributed per entity, so the entity (the program name in
	// Timekeep's case) is mandatory. Validate the payload before switching the user's data
	// space into integration mode, so that a malformed request cannot flip it by accident.
	// ParseHeartbeats() restores the request body afterwards, so the regular handler below
	// can parse it again.
	heartbeats, err := routeutils.ParseHeartbeats(r)
	if err != nil {
		conf.Log().Request(r).Error("error occurred", "error", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}
	if len(heartbeats) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("no valid heartbeat object given"))
		return
	}
	for _, heartbeat := range heartbeats {
		if heartbeat == nil || strings.TrimSpace(heartbeat.Entity) == "" || heartbeat.Time.T().IsZero() {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("invalid heartbeat object: entity and time must not be empty"))
			return
		}
	}

	// A user (usually one dedicated Timekeep sub-user) becomes an integration data space on
	// its first integration heartbeat. The flag is persisted, so it survives restarts.
	if !user.IntegrationMode {
		user.IntegrationMode = true
		if _, err := h.userSrvc.Update(user); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(conf.ErrInternalServerError))
			conf.Log().Request(r).Error("failed to mark user as integration data space", "userID", user.ID, "error", err)
			return
		}
	}

	// Re-use the regular heartbeat pipeline (validation, placeholder resolution, machine /
	// editor / OS extraction, duplicate filtering, insertion and response formatting).
	h.heartbeatHandler.Post(w, r)
}
