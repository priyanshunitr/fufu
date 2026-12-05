package config

import "testing"

func TestReleaseGuardrails(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://test:test@localhost/test")
	t.Setenv("APP_ENV", "production")
	t.Setenv("AUTH_MODE", "")
	t.Setenv("PUBLIC_RELEASE_READY", "false")
	if _, err := Load(); err == nil {
		t.Fatal("release enabled without gates")
	}
	t.Setenv("PUBLIC_RELEASE_READY", "true")
	t.Setenv("AUTH_SECRET", "test-only-secret-at-least-thirty-two-characters")
	t.Setenv("SUPPORT_CONTACT", "support@example.test")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://example.test")
	if _, err := Load(); err == nil {
		t.Fatal("insecure release origin")
	}
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://example.test")
	if cfg, err := Load(); err != nil || cfg.AuthMode != "password" {
		t.Fatal(err)
	}
	t.Setenv("AUTH_MODE", "local")
	if _, err := Load(); err == nil {
		t.Fatal("production allowed code-free local sign-in")
	}
	t.Setenv("AUTH_MODE", "invalid")
	if _, err := Load(); err == nil {
		t.Fatal("unknown auth mode allowed")
	}
}

func TestMigrationConnectionSelection(t *testing.T) {
	const pooled = "postgresql://owner:secret@ep-test-pooler.ap-south-1.aws.neon.tech/neondb?sslmode=require"
	const direct = "postgresql://owner:secret@ep-test.ap-south-1.aws.neon.tech/neondb?sslmode=require"
	const local = "postgres://test:test@localhost/fufu_test?sslmode=disable"
	for _, tc := range []struct {
		name, app, unpooled, want string
		wantError                 bool
	}{
		{"explicit direct", pooled, direct, direct, false},
		{"direct app fallback", direct, "", direct, false},
		{"local fallback", local, "", local, false},
		{"missing direct for pooler", pooled, "", "", true},
		{"pooler supplied as direct", pooled, pooled, "", true},
		{"invalid URL", local, "postgres://user:secret@localhost:bad/db", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Config{DatabaseURL: tc.app, DatabaseURLUnpooled: tc.unpooled}
			got, err := cfg.MigrationURL()
			if (err != nil) != tc.wantError || got != tc.want {
				t.Fatal("unexpected migration connection selection or error")
			}
		})
	}
}
