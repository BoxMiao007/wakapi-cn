package middlewares

import (
	"net/http"

	"github.com/muety/wakapi/services"
)

// SubUserCookieKey is the cookie that remembers which sub-user (data space) the
// current browser session is viewing.
const SubUserCookieKey = "wakapi_subuser"

// SubUserMiddleware swaps the request principal for one of the currently logged-in
// user's own sub-users, based on the SubUserCookieKey cookie. It only ever swaps to a
// sub-user that is directly owned by the authenticated user, so it cannot be used to
// view other people's data.
type SubUserMiddleware struct {
	userSrvc services.IUserService
}

func NewSubUserMiddleware(userService services.IUserService) *SubUserMiddleware {
	return &SubUserMiddleware{userSrvc: userService}
}

func (m *SubUserMiddleware) Handler(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.ServeHTTP(w, r, h.ServeHTTP)
	})
}

func (m *SubUserMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request, next http.HandlerFunc) {
	principal := GetPrincipal(r)
	if principal != nil && principal.ParentID == "" {
		if cookie, err := r.Cookie(SubUserCookieKey); err == nil && cookie.Value != "" && cookie.Value != principal.ID {
			if subUser, err := m.userSrvc.GetUserById(cookie.Value); err == nil && subUser.ParentID == principal.ID {
				SetPrincipal(r, subUser)
			}
		}
	}
	next(w, r)
}
