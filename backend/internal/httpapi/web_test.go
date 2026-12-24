package httpapi

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestWebEntryAndAssetRoutes(t *testing.T) {
	handler := NewHandler(fakeDatabase{}, nil, http.NotFoundHandler())
	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Accept", "text/html")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	index := get("/")
	if index.Code != 200 || !strings.Contains(index.Body.String(), "id=\"root\"") {
		t.Fatal("missing browser entry point")
	}
	for _, path := range []string{"/sign-in", "/discover", "/chat/123", "/community/designers?tab=posts"} {
		if res := get(path); res.Code != 200 || res.Body.String() != index.Body.String() {
			t.Errorf("reload failed for %s", path)
		}
	}
	for _, path := range []string{"/api/v1/missing", "/api/missing", "/health/missing", "/assets/missing.js", "/.env"} {
		if res := get(path); res.Code != 404 || strings.Contains(res.Body.String(), "id=\"root\"") {
			t.Errorf("unexpected fallback for %s: %d", path, res.Code)
		}
	}
	assets := regexp.MustCompile(`(?:src|href)="(/[^"]+)"`).FindAllStringSubmatch(index.Body.String(), -1)
	if len(assets) < 3 {
		t.Fatal("missing browser assets")
	}
	for _, match := range assets {
		res := get(match[1])
		if res.Code != 200 || res.Body.Len() == 0 || strings.Contains(res.Header().Get("Content-Type"), "text/html") {
			t.Errorf("broken browser asset %s", match[1])
		}
	}
}

func TestWebAPIOriginAndSession(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("fufu_session")
		if err != nil || cookie.Value != "test" || r.Header.Get("X-CSRF-Token") != "test-csrf" {
			t.Error("session not forwarded")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	handler := NewHandler(fakeDatabase{}, nil, api)
	for _, test := range []struct {
		origin string
		status int
	}{
		{"https://fufu.example", 204},
		{"https://fufu.example.other", 403},
		{"http://fufu.example", 403},
		{"null", 403},
	} {
		req := httptest.NewRequest("POST", "http://fufu.example/api/v1/dating-actions", nil)
		req.AddCookie(&http.Cookie{Name: "fufu_session", Value: "test"})
		req.Header.Set("Origin", test.origin)
		req.Header.Set("X-CSRF-Token", "test-csrf")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != test.status || res.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("unexpected response for %s: %d", test.origin, res.Code)
		}
	}
}
