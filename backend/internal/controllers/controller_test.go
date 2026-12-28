package controllers

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

func TestDecodeJSON(t *testing.T) {
	for _, tc := range []struct {
		name, contentType, body, wantError string
	}{
		{"valid", "application/json; charset=utf-8", `{"email":"a@example.test"}`, ""},
		{"content type", "text/plain", "{}", "Send a JSON request."},
		{"unknown field", "application/json", `{"admin":true}`, "Check the request fields."},
		{"trailing object", "application/json", "{} {}", "Send exactly one JSON object."},
		{"oversized", "application/json", `{"email":"` + strings.Repeat("a", 64<<10) + `"}`, "Check the request fields."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", tc.contentType)
			var in models.RequestCodeInput
			err := decode(httptest.NewRecorder(), req, &in)
			if tc.wantError == "" {
				if err != nil || in.Email != "a@example.test" {
					t.Fatalf("got input %+v, error %v", in, err)
				}
			} else if !errors.Is(err, services.Bad(tc.wantError)) {
				t.Fatalf("got %v, want %q", err, tc.wantError)
			}
		})
	}
}
