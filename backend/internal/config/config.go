package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port                string
	DatabaseURL         string
	DatabaseURLUnpooled string
	AllowedOrigins      []string
	Environment         string
	AuthMode            string
	AuthSecret          string
	MediaDir            string
	MediaStorage        string
	AWSRegion           string
	S3Bucket            string
	S3Prefix            string
	SMTPHost            string
	SMTPPort            string
	SMTPFrom            string
	SMTPUsername        string
	SMTPPassword        string
	BlockedTerms        []string
}

func Load() (Config, error) {
	cfg := Config{
		Port:                strings.TrimSpace(os.Getenv("PORT")),
		DatabaseURL:         strings.TrimSpace(os.Getenv("DATABASE_URL")),
		DatabaseURLUnpooled: strings.TrimSpace(os.Getenv("DATABASE_URL_UNPOOLED")),
		Environment:         env("APP_ENV", "development"),
		AuthMode:            env("AUTH_MODE", ""),
		AuthSecret:          os.Getenv("AUTH_SECRET"),
		MediaDir:            env("MEDIA_DIR", ".local/media"),
		MediaStorage:        env("MEDIA_STORAGE", "local"),
		AWSRegion:           env("AWS_REGION", ""),
		S3Bucket:            env("S3_BUCKET", ""),
		S3Prefix:            env("S3_PREFIX", "fufu/photos/"),
		SMTPHost:            env("SMTP_HOST", "127.0.0.1"),
		SMTPPort:            env("SMTP_PORT", "1025"),
		SMTPFrom:            env("SMTP_FROM", "hello@fufu.local"),
		SMTPUsername:        os.Getenv("SMTP_USERNAME"),
		SMTPPassword:        os.Getenv("SMTP_PASSWORD"),
		BlockedTerms:        strings.Split(os.Getenv("CONTENT_BLOCKED_TERMS"), ","),
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("PORT must be a number between 1 and 65535")
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required; copy backend/.env.example to backend/.env")
	}
	if cfg.MediaStorage != "local" && cfg.MediaStorage != "s3" {
		return Config{}, fmt.Errorf("MEDIA_STORAGE must be local or s3")
	}
	if cfg.MediaStorage == "s3" && (cfg.AWSRegion == "" || cfg.S3Bucket == "") {
		return Config{}, fmt.Errorf("S3 storage requires AWS_REGION and S3_BUCKET")
	}
	if cfg.Environment != "development" && cfg.Environment != "staging" && cfg.Environment != "production" {
		return Config{}, fmt.Errorf("APP_ENV must be development, staging or production")
	}
	if cfg.AuthMode == "" {
		cfg.AuthMode = "password"
		if cfg.Environment == "development" {
			cfg.AuthMode = "local"
		}
	}
	if cfg.AuthMode != "local" && cfg.AuthMode != "password" && cfg.AuthMode != "email_code" {
		return Config{}, fmt.Errorf("AUTH_MODE must be local, password or email_code")
	}
	if cfg.AuthMode == "local" && cfg.Environment != "development" {
		return Config{}, fmt.Errorf("code-free local sign-in is available only in development")
	}
	if cfg.Environment != "development" {
		if os.Getenv("PUBLIC_RELEASE_READY") != "true" {
			return Config{}, fmt.Errorf("complete the documented release gates before setting PUBLIC_RELEASE_READY=true")
		}
		if len(cfg.AuthSecret) < 32 || strings.HasPrefix(cfg.AuthSecret, "replace-") {
			return Config{}, fmt.Errorf("configure a random AUTH_SECRET")
		}
		if strings.TrimSpace(os.Getenv("SUPPORT_CONTACT")) == "" {
			return Config{}, fmt.Errorf("SUPPORT_CONTACT is required for release")
		}
	}
	for _, origin := range strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			if origin == "*" || (cfg.Environment != "development" && !strings.HasPrefix(origin, "https://")) {
				return Config{}, fmt.Errorf("configure explicit HTTPS web origins for release")
			}
			cfg.AllowedOrigins = append(cfg.AllowedOrigins, origin)
		}
	}
	return cfg, nil
}

// MigrationURL uses a direct connection for DDL and other session-sensitive work.
// Local PostgreSQL and a direct Neon DATABASE_URL need no second setting.
func (c Config) MigrationURL() (string, error) {
	value := c.DatabaseURLUnpooled
	if value == "" {
		value = c.DatabaseURL
	}
	u, err := url.Parse(value)
	if err != nil {
		return "", fmt.Errorf("invalid migration database URL")
	}
	if strings.HasSuffix(u.Hostname(), ".neon.tech") && strings.Contains(strings.Split(u.Hostname(), ".")[0], "-pooler") {
		return "", fmt.Errorf("set DATABASE_URL_UNPOOLED to the direct Neon connection string (Connection pooling off)")
	}
	return value, nil
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
