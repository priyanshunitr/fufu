// Package controllers translates HTTP requests and service results.
package controllers

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"

	"fufu/backend/internal/models"
	"fufu/backend/internal/services"
)

type Controller struct {
	service *services.Service
}

func New(service *services.Service) *Controller { return &Controller{service: service} }

type Access uint8

const (
	Public Access = iota
	SignedIn
	Adult
)

type Endpoint func(http.ResponseWriter, *http.Request) error
type identityKey struct{}

func who(r *http.Request) models.Identity { return r.Context().Value(identityKey{}).(models.Identity) }

func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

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
func jsonBody[T any](w http.ResponseWriter, r *http.Request) func() (T, error) {
	return func() (T, error) {
		var in T
		err := decode(w, r, &in)
		return in, err
	}
}

func (c *Controller) session(w http.ResponseWriter, session *models.Session) {
	response := map[string]string{"csrf_token": session.CSRF}
	if session.Client == "web" {
		c.setCookie(w, session.Token, 7*24*3600)
	} else {
		response["token"] = session.Token
	}
	write(w, 200, response)
}

func (c *Controller) setCookie(w http.ResponseWriter, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: "fufu_session", Value: value, Path: "/", HttpOnly: true, Secure: c.service.Options.SecureCookies, SameSite: http.SameSiteStrictMode, MaxAge: age})
}
