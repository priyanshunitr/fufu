package controllers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"fufu/backend/internal/services"
)

func (c *Controller) Wrap(pattern string, access Access, fn Endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		r = r.WithContext(ctx)
		if access != Public {
			writeRequest := r.Method != "GET" && r.Method != "HEAD"
			var raw string
			var csrf *string
			if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
				raw = strings.TrimPrefix(h, "Bearer ")
			} else if cookie, err := r.Cookie("fufu_session"); err == nil {
				raw = cookie.Value
				if writeRequest {
					value := r.Header.Get("X-CSRF-Token")
					csrf = &value
				}
			}
			actor, err := c.service.Authenticate(ctx, raw, csrf, access == Adult)
			if err == nil && writeRequest {
				err = c.service.LimitWrite(ctx, actor.ID)
			}
			if err != nil {
				writeError(w, pattern, err)
				return
			}
			r = r.WithContext(context.WithValue(ctx, identityKey{}, actor))
		}
		if err := fn(w, r); err != nil {
			writeError(w, pattern, err)
		}
	}
}

func writeError(w http.ResponseWriter, pattern string, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}
	f, ok := services.AsFailure(err)
	if !ok {
		slog.Error("request failed", "route", pattern)
		f = services.Failure{Status: 500, Code: "internal_error", Message: "Something went wrong. Please try again."}
	}
	write(w, f.Status, map[string]any{"error": map[string]string{"code": f.Code, "message": f.Message}})
}
