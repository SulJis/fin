package bootstrap

import (
	"strings"
	"testing"
	"time"

	"github.com/caarlos0/env/v11"
)

func TestLoadConfigDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := loadConfig(env.Options{Environment: map[string]string{}})
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.Env != "development" {
		t.Fatalf("unexpected env: %q", cfg.Env)
	}
	if cfg.Logging.Level != "debug" {
		t.Fatalf("unexpected logging level: %q", cfg.Logging.Level)
	}
	if cfg.HTTP.Port != 8080 {
		t.Fatalf("unexpected http port: %d", cfg.HTTP.Port)
	}
	if cfg.Swagger.BasePath != "/api/v1" {
		t.Fatalf("unexpected swagger base path: %q", cfg.Swagger.BasePath)
	}
	if cfg.Swagger.Schemes != "http" {
		t.Fatalf("unexpected swagger schemes: %q", cfg.Swagger.Schemes)
	}
	if cfg.HTTP.ReadTimeout != 10*time.Second {
		t.Fatalf("unexpected read timeout: %s", cfg.HTTP.ReadTimeout)
	}
	if cfg.Identity.SessionTTL != 720*time.Hour {
		t.Fatalf("unexpected identity session ttl: %s", cfg.Identity.SessionTTL)
	}
	if cfg.Postgres.Host != "localhost" {
		t.Fatalf("unexpected postgres host: %q", cfg.Postgres.Host)
	}
	if cfg.Postgres.Port != 5432 {
		t.Fatalf("unexpected postgres port: %d", cfg.Postgres.Port)
	}
	if cfg.Postgres.Database != "fin" {
		t.Fatalf("unexpected postgres database: %q", cfg.Postgres.Database)
	}
	if cfg.Postgres.SSLMode != "disable" {
		t.Fatalf("unexpected postgres ssl mode: %q", cfg.Postgres.SSLMode)
	}
}

func TestLoadConfigValidation(t *testing.T) {
	t.Parallel()

	_, err := loadConfig(env.Options{Environment: map[string]string{
		"LOGGING_LEVEL":        "verbose",
		"HTTP_PORT":            "70000",
		"SWAGGER_BASE_PATH":    "v1",
		"SWAGGER_SCHEMES":      "ftp",
		"POSTGRES_SSL_MODE":    "broken",
		"POSTGRES_MAX_CONNS":   "0",
		"IDENTITY_SESSION_TTL": "0s",
	}})
	if err == nil {
		t.Fatal("expected validation error")
	}

	message := err.Error()
	for _, fragment := range []string{
		"LOGGING_LEVEL",
		"HTTP_PORT",
		"SWAGGER_BASE_PATH",
		"SWAGGER_SCHEMES",
		"POSTGRES_SSL_MODE",
		"POSTGRES_MAX_CONNS",
		"IDENTITY_SESSION_TTL",
	} {
		if !strings.Contains(message, fragment) {
			t.Fatalf("expected error to contain %q, got %q", fragment, message)
		}
	}
}

func TestPostgresDSN(t *testing.T) {
	t.Parallel()

	dsn := PostgresConfig{
		Host:           "db",
		Port:           5432,
		User:           "fin",
		Password:       "secret",
		Database:       "fin_dev",
		SSLMode:        "disable",
		ConnectTimeout: 5 * time.Second,
	}.DSN()

	for _, fragment := range []string{
		"postgres://fin:secret@db:5432/fin_dev",
		"sslmode=disable",
		"connect_timeout=5",
	} {
		if !strings.Contains(dsn, fragment) {
			t.Fatalf("expected DSN to contain %q, got %q", fragment, dsn)
		}
	}
}
