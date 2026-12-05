package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"fufu/backend/internal/app"
	"fufu/backend/internal/config"
	"fufu/backend/internal/database"
	"fufu/backend/internal/httpapi"
	"fufu/backend/internal/mailer"
	"fufu/backend/internal/media"
	"fufu/backend/migrations"

	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		slog.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Run from backend/. Real environment variables take precedence over .env.
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("could not load backend .env file")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if len(cfg.AuthSecret) < 32 || strings.HasPrefix(cfg.AuthSecret, "replace-") {
		return fmt.Errorf("set AUTH_SECRET to a random value of at least 32 characters")
	}
	if err := migrations.Check(ctx, pool); err != nil {
		return err
	}
	storageCtx, cancelStorage := context.WithTimeout(ctx, 25*time.Second)
	store, err := media.NewStore(storageCtx, media.Settings{Driver: cfg.MediaStorage, LocalDir: cfg.MediaDir, CloudName: cfg.CloudinaryCloudName, APIKey: cfg.CloudinaryAPIKey, APISecret: cfg.CloudinaryAPISecret, Prefix: cfg.CloudinaryPrefix})
	cancelStorage()
	if err != nil {
		return err
	}
	api := app.New(pool, app.Options{LocalSignIn: cfg.AuthMode == "local", PasswordSignIn: cfg.AuthMode == "password", Secret: cfg.AuthSecret, SecureCookies: cfg.Environment != "development", MediaDir: cfg.MediaDir, MediaStore: store, BlockedTerms: cfg.BlockedTerms, Mailer: mailer.SMTP{Host: cfg.SMTPHost, Port: cfg.SMTPPort, From: cfg.SMTPFrom, Username: cfg.SMTPUsername, Password: cfg.SMTPPassword, RequireTLS: cfg.Environment != "development"}})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.NewHandler(pool, cfg.AllowedOrigins, api),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("API starting", "port", cfg.Port)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		slog.Info("API shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown: %w", err)
		}
		if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
