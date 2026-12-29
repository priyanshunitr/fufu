package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"fufu/backend/internal/services"
)

type fakeDatabase struct {
	err error
}

func (db fakeDatabase) Ping(context.Context) error { return db.err }

func TestHealth(t *testing.T) {
	router := newAPIRouter(services.New(nil, services.Options{}))
	for _, tc := range []struct {
		name     string
		path     string
		dbErr    error
		wantCode int
		wantDB   string
	}{
		{"liveness does not need database", "/health/live", errors.New("offline"), http.StatusOK, ""},
		{"readiness connected", "/health/ready", nil, http.StatusOK, "connected"},
		{"readiness disconnected", "/health/ready", errors.New("private connection details"), http.StatusServiceUnavailable, "disconnected"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			newHTTPHandler(fakeDatabase{err: tc.dbErr}, nil, router).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rr.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d", rr.Code, tc.wantCode)
			}
			var body map[string]string
			if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["database"] != tc.wantDB {
				t.Fatalf("database = %q, want %q", body["database"], tc.wantDB)
			}
			if len(body) > 2 {
				t.Fatalf("unexpected health response: %v", body)
			}
		})
	}
}

func TestCORS(t *testing.T) {
	router := newAPIRouter(services.New(nil, services.Options{}))
	handler := newHTTPHandler(fakeDatabase{}, []string{"http://localhost:8081"}, router)
	for _, tc := range []struct {
		name   string
		origin string
		method string
		status int
		allow  string
	}{
		{"native request", "", http.MethodGet, http.StatusOK, ""},
		{"web request", "http://localhost:8081", http.MethodGet, http.StatusOK, "http://localhost:8081"},
		{"preflight", "http://localhost:8081", http.MethodOptions, http.StatusNoContent, "http://localhost:8081"},
		{"untrusted origin", "https://other.example", http.MethodGet, http.StatusForbidden, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, "/health/ready", nil)
			req.Header.Set("Origin", tc.origin)
			handler.ServeHTTP(rr, req)
			if rr.Code != tc.status || rr.Header().Get("Access-Control-Allow-Origin") != tc.allow {
				t.Fatalf("unexpected CORS response: %d %v", rr.Code, rr.Header())
			}
		})
	}
}

// Use a real HTTP server because ResponseRecorder doesn't strip HEAD bodies.
func TestMountedAPI(t *testing.T) {
	const origin = "https://client.example"
	router := newAPIRouter(services.New(nil, services.Options{}))
	server := httptest.NewServer(newHTTPHandler(fakeDatabase{}, []string{origin}, router))
	defer server.Close()

	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"HEAD", "/health/live", 200},
		{"HEAD", "/health/ready", 200},
		{"HEAD", "/api/v1/auth/options", 200},
		{"HEAD", "/api/v1/me", 401},
		{"OPTIONS", "/api/v1/me", 204},
		{"GET", "/auth/options", 404},
		{"GET", "/api/v1/health/live", 404},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req, err := http.NewRequest(tc.method, server.URL+tc.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Origin", origin)
			res, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if res.StatusCode != tc.status || res.Header.Get("Access-Control-Allow-Origin") != origin ||
				res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Fatalf("unexpected response %d %v", res.StatusCode, res.Header)
			}
			if tc.method == http.MethodHead {
				if body, err := io.ReadAll(res.Body); err != nil || len(body) != 0 {
					t.Fatalf("HEAD body %q, error %v", body, err)
				}
			}
		})
	}
}
