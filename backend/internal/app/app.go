// Package app wires the HTTP API and preserves the shared worker entry points.
package app

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"fufu/backend/internal/controllers"
	"fufu/backend/internal/routes"
	"fufu/backend/internal/services"
)

type Options = services.Options
type Mailer = services.Mailer
type App struct {
	*services.Service
	Mux *http.ServeMux
}

func New(db *pgxpool.Pool, options Options) *App {
	service := services.New(db, options)
	controller := controllers.New(service)
	return &App{Service: service, Mux: routes.New(controller, options.LocalSignIn, options.PasswordSignIn)}
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.Mux.ServeHTTP(w, r) }

func EncryptSecret(key, plain string) ([]byte, error) {
	return services.EncryptSecret(key, plain)
}
