package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeDatabase struct {
	err error
}

func (db fakeDatabase) Ping(context.Context) error { return db.err }

func TestHealth(t *testing.T) {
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
			NewHandler(fakeDatabase{err: tc.dbErr}, nil).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, tc.path, nil))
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
			NewHandler(fakeDatabase{}, []string{"http://localhost:8081"}).ServeHTTP(rr, req)
			if rr.Code != tc.status || rr.Header().Get("Access-Control-Allow-Origin") != tc.allow {
				t.Fatalf("unexpected CORS response: %d %v", rr.Code, rr.Header())
			}
		})
	}
}
