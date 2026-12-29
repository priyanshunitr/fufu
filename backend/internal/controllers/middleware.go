package controllers

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/services"
)

func RequestTimeout(ctx *gin.Context) {
	deadline, cancel := context.WithTimeout(ctx.Request.Context(), 15*time.Second)
	defer cancel()
	ctx.Request = ctx.Request.WithContext(deadline)
	ctx.Next()
}

// A cookie-authenticated write always requires CSRF, even if the header is absent.
func Authenticate(sessions *services.SessionService, requireAdult bool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		r := ctx.Request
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
		actor, err := sessions.Authenticate(r.Context(), raw, csrf, requireAdult)
		if err == nil && writeRequest {
			err = sessions.LimitWrite(r.Context(), actor.ID)
		}
		if err != nil {
			fail(ctx, err)
			return
		}
		ctx.Set(identityKey, actor)
		ctx.Next()
	}
}

func fail(ctx *gin.Context, err error) {
	ctx.Abort()
	if errors.Is(err, context.Canceled) {
		return
	}
	f, ok := services.AsFailure(err)
	if !ok {
		slog.Error("request failed", "route", ctx.Request.Method+" "+ctx.FullPath())
		f = services.Failure{Status: 500, Code: "internal_error", Message: "Something went wrong. Please try again."}
	}
	writeJSON(ctx, f.Status, map[string]any{"error": map[string]string{"code": f.Code, "message": f.Message}})
}
