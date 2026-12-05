package database

import (
	"strings"
	"testing"
	"time"
)

func TestNeonConnectionSecurity(t *testing.T) {
	const base = "postgresql://owner:private-test-password@ep-test-pooler.ap-south-1.aws.neon.tech/neondb"
	for _, mode := range []string{"disable", "allow", "prefer"} {
		t.Run(mode, func(t *testing.T) {
			if _, err := poolConfig(base + "?sslmode=" + mode); err == nil {
				t.Fatal("accepted a Neon connection that permits plaintext")
			} else if strings.Contains(err.Error(), "private-test-password") {
				t.Fatal("error exposed a password")
			}
		})
	}
	for _, mode := range []string{"require", "verify-full"} {
		t.Run(mode, func(t *testing.T) {
			cfg, err := poolConfig(base + "?sslmode=" + mode + "&channel_binding=require")
			if err != nil {
				t.Fatal(err)
			}
			if cfg.ConnConfig.TLSConfig == nil || cfg.ConnConfig.ConnectTimeout < 15*time.Second {
				t.Fatal("expected TLS and remote startup allowance")
			}
			if _, leaked := cfg.ConnConfig.RuntimeParams["channel_binding"]; leaked {
				t.Fatal("channel_binding must be handled by pgx, not sent as a Postgres runtime parameter")
			}
		})
	}
}

func TestLocalDatabaseAndRedactedParseErrors(t *testing.T) {
	cfg, err := poolConfig("postgres://test:test@localhost/fufu_test?sslmode=disable&connect_timeout=20")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ConnConfig.ConnectTimeout != 20*time.Second {
		t.Fatal("explicit connection timeout was not preserved")
	}
	_, err = poolConfig("postgres://owner:private-test-password@localhost:bad/db")
	if err == nil || strings.Contains(err.Error(), "private-test-password") {
		t.Fatal("invalid connection string must fail without exposing credentials")
	}
}
