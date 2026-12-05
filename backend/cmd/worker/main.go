package main

import (
	"context"
	"flag"
	"fufu/backend/internal/app"
	"fufu/backend/internal/config"
	"fufu/backend/internal/database"
	"fufu/backend/internal/media"
	"fufu/backend/migrations"
	"github.com/joho/godotenv"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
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
	storageCtx, cancelStorage := context.WithTimeout(ctx, 25*time.Second)
	store, err := media.NewStore(storageCtx, media.Settings{Driver: cfg.MediaStorage, LocalDir: cfg.MediaDir, CloudName: cfg.CloudinaryCloudName, APIKey: cfg.CloudinaryAPIKey, APISecret: cfg.CloudinaryAPISecret, Prefix: cfg.CloudinaryPrefix})
	cancelStorage()
	if err != nil {
		slog.Error("Media storage unavailable", "error", err)
		os.Exit(1)
	}
	service := app.New(db, app.Options{MediaDir: cfg.MediaDir, MediaStore: store})
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	var nextOrphanScan time.Time
	for {
		pass, cancel := context.WithTimeout(ctx, 25*time.Second)
		err = service.CleanupAccounts(pass)
		if err == nil && (*once || time.Now().After(nextOrphanScan)) {
			err = service.CleanupOrphanMedia(pass)
			if err == nil {
				nextOrphanScan = time.Now().Add(time.Hour)
			}
		}
		cancel()
		if err != nil {
			slog.Error("Cleanup failed; pending jobs will be retried")
		} else {
			if e := os.MkdirAll(cfg.MediaDir, 0700); e != nil {
				err = e
			} else {
				err = os.WriteFile(filepath.Join(cfg.MediaDir, ".worker-heartbeat"), []byte(time.Now().UTC().Format(time.RFC3339)), 0600)
			}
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
