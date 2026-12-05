package main

import (
	"context"
	"fufu/backend/internal/config"
	"fufu/backend/internal/database"
	"fufu/backend/migrations"
	"github.com/joho/godotenv"
	"log"
	"time"
)

func main() {
	_ = godotenv.Load(".env")
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	databaseURL, err := cfg.MigrationURL()
	if err != nil {
		log.Fatal(err)
	}
	pool, err := database.Open(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err = migrations.Apply(ctx, pool); err != nil {
		log.Fatal(err)
	}
	log.Print("Database migrations are up to date")
}
