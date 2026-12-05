package config

import "testing"

func TestReleaseGuardrails(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://test:test@localhost/test")
	t.Setenv("APP_ENV", "production")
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
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
}
