package config_test

import (
	"strings"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("SHUTDOWN_TIMEOUT_SEC", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("READY_REQUIRE_DB", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("HTTPAddr = %q, want :8080", cfg.HTTPAddr)
	}
	if cfg.AppEnv != "development" {
		t.Fatalf("AppEnv = %q, want development", cfg.AppEnv)
	}
}

func TestLoadInvalidAppEnv(t *testing.T) {
	t.Setenv("APP_ENV", "staging")
	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("READY_REQUIRE_DB", "false")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for invalid APP_ENV")
	}
}

func TestLoadReadyRequireDBWithoutDatabaseURL(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("READY_REQUIRE_DB", "true")
	t.Setenv("DATABASE_URL", "")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error when READY_REQUIRE_DB without DATABASE_URL")
	}
	if strings.Contains(err.Error(), "postgres://") {
		t.Fatalf("error leaked connection material: %s", err.Error())
	}
}

func TestLoadInvalidShutdownTimeout(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("SHUTDOWN_TIMEOUT_SEC", "0")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for SHUTDOWN_TIMEOUT_SEC=0")
	}
}

func TestRedactedOmitsDatabaseURL(t *testing.T) {
	cfg := config.Config{
		AppEnv:         "development",
		HTTPAddr:       ":8080",
		LogLevel:       "info",
		DatabaseURL:    "postgres://user:supersecret@localhost:5432/ragdesk",
		ReadyRequireDB: false,
	}
	redacted := cfg.Redacted()
	for _, v := range redacted {
		s, ok := v.(string)
		if !ok {
			continue
		}
		if strings.Contains(s, "supersecret") || strings.Contains(s, "postgres://") {
			t.Fatalf("redacted config contains secret: %#v", redacted)
		}
	}
	if redacted["database_url_set"] != true {
		t.Fatalf("database_url_set = %#v, want true", redacted["database_url_set"])
	}
}
