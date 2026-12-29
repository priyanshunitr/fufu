// Package controllers translates HTTP requests and service results.
package controllers

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

const identityKey = "fufu.identity"

func who(ctx *gin.Context) models.Identity {
	return ctx.MustGet(identityKey).(models.Identity)
}

// Keep the existing content type and newline for clients of the v1 API.
func writeJSON(ctx *gin.Context, status int, body any) {
	ctx.Header("Content-Type", "application/json")
	ctx.JSON(status, body)
	_, _ = ctx.Writer.WriteString("\n")
}

// Gin's default binding accepts unknown fields and trailing objects.
// Preserve the v1 body size limit and validation errors.
func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return services.Bad("Send a JSON request.")
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return services.Bad("Check the request fields.")
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		return services.Bad("Send exactly one JSON object.")
	}
	return nil
}

func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// jsonBody defers decoding until the service has checked permissions and limits.
// The service only sees a typed input and never needs the HTTP request.
func jsonBody[T any](ctx *gin.Context) func() (T, error) {
	return func() (T, error) {
		var in T
		err := decode(ctx.Writer, ctx.Request, &in)
		return in, err
	}
}

func sendSession(ctx *gin.Context, session *models.Session, secure bool) {
	response := map[string]string{"csrf_token": session.CSRF}
	if session.Client == "web" {
		setCookie(ctx, session.Token, 7*24*3600, secure)
	} else {
		response["token"] = session.Token
	}
	writeJSON(ctx, http.StatusOK, response)
}

func setCookie(ctx *gin.Context, value string, age int, secure bool) {
	http.SetCookie(ctx.Writer, &http.Cookie{Name: "fufu_session", Value: value, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode, MaxAge: age})
}
