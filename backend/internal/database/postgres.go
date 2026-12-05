package database

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func poolConfig(databaseURL string) (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		// Driver parse errors can contain credentials from the connection string.
		return nil, fmt.Errorf("invalid DATABASE_URL")
	}
	// A Neon connection must never fall back to plaintext.
	if strings.HasSuffix(strings.ToLower(cfg.ConnConfig.Host), ".neon.tech") {
		if cfg.ConnConfig.TLSConfig == nil {
			return nil, fmt.Errorf("Neon requires TLS; keep sslmode=require or sslmode=verify-full in the connection string")
		}
		for _, fallback := range cfg.ConnConfig.Fallbacks {
			if fallback.TLSConfig == nil {
				return nil, fmt.Errorf("Neon requires TLS without plaintext fallback; use sslmode=require or sslmode=verify-full")
			}
		}
	}
	cfg.MaxConns = 10
	cfg.MinConns = 0
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 5 * time.Minute
	// Allow time for a remote compute to wake up, while honoring an explicit timeout.
	if cfg.ConnConfig.ConnectTimeout == 0 {
		cfg.ConnConfig.ConnectTimeout = 15 * time.Second
	}
	return cfg, nil
}

func Open(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := poolConfig(databaseURL)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("could not create PostgreSQL connection pool")
	}
	pingCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("PostgreSQL is unavailable; check DATABASE_URL, database availability, TLS and network access")
	}
	return pool, nil
}
