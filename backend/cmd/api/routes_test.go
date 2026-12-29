package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"fufu/backend/internal/services"
)

// These patterns predate the layer split. Check the Gin route table, including
// mode-dependent auth endpoints and the exact method on each path.
func TestRouteContract(t *testing.T) {
	for _, mode := range []string{"email_code", "local", "password"} {
		t.Run(mode, func(t *testing.T) {
			api := newTestAPI(nil, services.Options{LocalSignIn: mode == "local", PasswordSignIn: mode == "password"})
			registered := make(map[string]bool)
			for _, route := range api.router.Routes() {
				registered[route.Method+" "+strings.ReplaceAll(route.Path, ":id", "{id}")] = true
			}
			for _, pattern := range []string{
				"DELETE /api/v1/comments/{id}",
				"DELETE /api/v1/communities/{id}/membership",
				"DELETE /api/v1/matches/{id}",
				"DELETE /api/v1/matches/{id}/inbox",
				"DELETE /api/v1/me",
				"DELETE /api/v1/me/blocks/{id}",
				"DELETE /api/v1/me/dating-profile/discovery",
				"DELETE /api/v1/me/passes",
				"DELETE /api/v1/me/likes/{id}",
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
				"GET /api/v1/me/likes",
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
				"POST /api/v1/me/likes/{id}/message",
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
				got := ""
				if registered[pattern] {
					got = pattern
					delete(registered, pattern)
				}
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
			for pattern := range registered {
				t.Errorf("unexpected route %s", pattern)
			}
		})
	}
}

func TestRouterHTTPCompatibility(t *testing.T) {
	api := newTestAPI(nil, services.Options{})
	for _, tc := range []struct {
		method, path string
		status       int
		allow        string
	}{
		{"HEAD", "/api/v1/auth/options", 200, ""},
		{"HEAD", "/api/v1/me", 401, ""},
		{"POST", "/api/v1/auth/options", 405, "GET, HEAD"},
		{"PATCH", "/api/v1/me/photos", 405, "GET, HEAD, POST"},
		{"GET", "/api/v1/auth/options/", 404, ""},
		{"GET", "/api/v1/unknown", 404, ""},
		{"GET", "/api/v1/auth/local-sign-in", 404, ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rr := request(t, api, tc.method, tc.path, "", nil)
			if rr.Code != tc.status || rr.Header().Get("Allow") != tc.allow {
				t.Fatalf("got %d Allow %q, want %d Allow %q", rr.Code, rr.Header().Get("Allow"), tc.status, tc.allow)
			}
		})
	}
}

func TestRoutesRequireOnboarding(t *testing.T) {
	api, mail := fixture(t)
	const email = "before-onboarding@example.test"
	expect(t, request(t, api, "POST", "/api/v1/auth/request-code", "", map[string]string{"email": email}), 202)
	login := expect(t, request(t, api, "POST", "/api/v1/auth/verify-code", "", map[string]string{
		"email": email, "code": mail.codes[email], "client": "native",
	}), 200)
	token := login["token"].(string)
	expect(t, request(t, api, "GET", "/api/v1/me", token, nil), 200)
	for _, route := range api.router.Routes() {
		pattern := route.Method + " " + route.Path
		switch pattern {
		case "GET /api/v1/auth/options", "POST /api/v1/auth/request-code", "POST /api/v1/auth/verify-code",
			"POST /api/v1/auth/logout", "GET /api/v1/interests", "GET /api/v1/me", "DELETE /api/v1/me",
			"POST /api/v1/me/onboarding", "GET /api/v1/me/sessions", "DELETE /api/v1/me/sessions/:id",
			"POST /api/v1/support/appeals", "POST /api/v1/support/tickets", "GET /api/v1/me/support":
			continue
		}
		path := strings.ReplaceAll(route.Path, ":id", "example")
		rr := request(t, api, route.Method, path, token, nil)
		if rr.Code != 403 || !strings.Contains(rr.Body.String(), "onboarding_required") {
			t.Errorf("%s before onboarding returned %d %s", pattern, rr.Code, rr.Body.String())
		}
	}
}
