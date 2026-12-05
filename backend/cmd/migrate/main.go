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
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err = migrations.Apply(ctx, pool); err != nil {
		log.Fatal(err)
	}
	log.Print("Database migrations are up to date")
}
