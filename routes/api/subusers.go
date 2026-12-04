package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/muety/wakapi/helpers"
	"github.com/muety/wakapi/middlewares"
	"github.com/muety/wakapi/services"
)

// SubUsersApiHandler serves the data needed by the top navigation's "data space"
// switcher. It only ever exposes the current user's own sub-users.
type SubUsersApiHandler struct {
	userSrvc services.IUserService
}

func NewSubUsersApiHandler(userService services.IUserService) *SubUsersApiHandler {
	return &SubUsersApiHandler{userSrvc: userService}
}

type subUserItem struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	IsMain bool   `json:"is_main"`
}

type subUsersResponse struct {
	Active string        `json:"active"`
	Users  []subUserItem `json:"users"`
}

func (h *SubUsersApiHandler) RegisterRoutes(router chi.Router) {
	r := chi.NewRouter()
	r.Use(middlewares.NewApiAuthenticateMiddleware(h.userSrvc).Handler)
	r.Get("/", h.Get)
	router.Mount("/subusers", r)
}

func (h *SubUsersApiHandler) Get(w http.ResponseWriter, r *http.Request) {
	principal := middlewares.GetPrincipal(r)
	if principal == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	items := []subUserItem{{ID: principal.ID, Name: principal.DisplayName(), IsMain: true}}
	if subUsers, err := h.userSrvc.GetSubUsers(principal.ID); err == nil {
		for _, u := range subUsers {
			items = append(items, subUserItem{ID: u.ID, Name: u.DisplayName(), IsMain: false})
		}
	}

	active := principal.ID
	if cookie, err := r.Cookie(middlewares.SubUserCookieKey); err == nil && cookie.Value != "" {
		for _, item := range items {
			if item.ID == cookie.Value {
				active = cookie.Value
				break
			}
		}
	}

	helpers.RespondJSON(w, r, http.StatusOK, subUsersResponse{Active: active, Users: items})
}
