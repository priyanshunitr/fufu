package app

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// These patterns predate the layer split. Check the actual mux, including
// mode-dependent auth endpoints and the exact method on each path.
func TestRouteContract(t *testing.T) {
	for _, mode := range []string{"email_code", "local", "password"} {
		t.Run(mode, func(t *testing.T) {
			api := New(nil, Options{LocalSignIn: mode == "local", PasswordSignIn: mode == "password"})
			for _, pattern := range []string{
				"DELETE /api/v1/comments/{id}",
				"DELETE /api/v1/communities/{id}/membership",
				"DELETE /api/v1/matches/{id}",
				"DELETE /api/v1/matches/{id}/inbox",
				"DELETE /api/v1/me",
				"DELETE /api/v1/me/blocks/{id}",
				"DELETE /api/v1/me/dating-profile/discovery",
				"DELETE /api/v1/me/passes",
				"DELETE /api/v1/me/photos/{id}",
				"DELETE /api/v1/me/sessions/{id}",
				"DELETE /api/v1/posts/{id}",
				"DELETE /api/v1/posts/{id}/reaction",
				"GET /api/v1/admin/actions",
				"GET /api/v1/admin/overview",
				"GET /api/v1/admin/reports",
				"GET /api/v1/admin/support",
				"GET /api/v1/auth/options",
				"GET /api/v1/communities",
				"GET /api/v1/communities/{id}",
				"GET /api/v1/communities/{id}/posts",
				"GET /api/v1/dating-profiles/{id}",
				"GET /api/v1/discovery",
				"GET /api/v1/feed",
				"GET /api/v1/interests",
				"GET /api/v1/matches",
				"GET /api/v1/matches/{id}",
				"GET /api/v1/matches/{id}/messages",
				"GET /api/v1/me",
				"GET /api/v1/me/blocks",
				"GET /api/v1/me/comments",
				"GET /api/v1/me/dating-profile",
				"GET /api/v1/me/notification-preferences",
				"GET /api/v1/me/photos",
				"GET /api/v1/me/posts",
				"GET /api/v1/me/reports",
				"GET /api/v1/me/sessions",
				"GET /api/v1/me/support",
				"GET /api/v1/media/{id}",
				"GET /api/v1/notifications",
				"GET /api/v1/posts/{id}",
				"GET /api/v1/posts/{id}/comments",
				"PATCH /api/v1/admin/communities/{id}",
				"PATCH /api/v1/admin/reports/{id}",
				"PATCH /api/v1/admin/support/{id}",
				"PATCH /api/v1/comments/{id}",
				"PATCH /api/v1/me/community-profile",
				"PATCH /api/v1/posts/{id}",
				"POST /api/v1/admin/communities",
				"POST /api/v1/admin/step-up",
				"POST /api/v1/auth/local-sign-in",
				"POST /api/v1/auth/logout",
				"POST /api/v1/auth/password-sign-in",
				"POST /api/v1/auth/register",
				"POST /api/v1/auth/request-code",
				"POST /api/v1/auth/verify-code",
				"POST /api/v1/communities/{id}/posts",
				"POST /api/v1/dating-actions",
				"POST /api/v1/matches/{id}/messages",
				"POST /api/v1/me/onboarding",
				"POST /api/v1/me/photos",
				"POST /api/v1/posts/{id}/comments",
				"POST /api/v1/reports",
				"POST /api/v1/support/appeals",
				"POST /api/v1/support/tickets",
				"PUT /api/v1/communities/{id}/membership",
				"PUT /api/v1/matches/{id}/read",
				"PUT /api/v1/me/blocks/{id}",
				"PUT /api/v1/me/dating-profile",
				"PUT /api/v1/me/notification-preferences",
				"PUT /api/v1/me/password",
				"PUT /api/v1/notifications/{id}/read",
				"PUT /api/v1/posts/{id}/reaction",
			} {
				method, path, _ := strings.Cut(pattern, " ")
				req := httptest.NewRequest(method, strings.ReplaceAll(path, "{id}", "example"), nil)
				_, got := api.Mux.Handler(req)
				want := pattern
				switch pattern {
				case "POST /api/v1/auth/local-sign-in":
					if mode != "local" {
						want = ""
					}
				case "POST /api/v1/auth/request-code", "POST /api/v1/auth/verify-code":
					if mode == "password" {
						want = ""
					}
				case "POST /api/v1/auth/register", "POST /api/v1/auth/password-sign-in", "PUT /api/v1/me/password":
					if mode != "password" {
						want = ""
					}
				}
				if got != want {
					t.Errorf("%s: got %q, want %q", pattern, got, want)
				}
				publicAuth := strings.HasPrefix(path, "/api/v1/auth/") && path != "/api/v1/auth/logout"
				if want != "" && !publicAuth && path != "/api/v1/support/appeals" {
					rr := httptest.NewRecorder()
					api.ServeHTTP(rr, req)
					if rr.Code != 401 {
						t.Errorf("%s: anonymous response %d", pattern, rr.Code)
					}
				}
			}
		})
	}
}
