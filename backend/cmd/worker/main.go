package main

import (
	"context"
	"flag"
	"fufu/backend/internal/app"
	"fufu/backend/internal/config"
	"fufu/backend/internal/database"
	"fufu/backend/migrations"
	"github.com/joho/godotenv"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	once := flag.Bool("once", false, "Run one cleanup pass and exit")
	flag.Parse()
	_ = godotenv.Load(".env")
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Invalid worker configuration")
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("Database unavailable")
		os.Exit(1)
	}
	defer db.Close()
	if err = migrations.Check(ctx, db); err != nil {
		slog.Error("Apply migrations before starting worker")
		os.Exit(1)
	}
	service := app.New(db, app.Options{MediaDir: cfg.MediaDir})
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		pass, cancel := context.WithTimeout(ctx, 25*time.Second)
		err = service.Cleanup(pass)
		cancel()
		if err != nil {
			slog.Error("Cleanup failed; pending jobs will be retried")
		} else {
			slog.Info("Cleanup pass complete")
		}
		if *once {
			if err != nil {
				os.Exit(1)
			}
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
