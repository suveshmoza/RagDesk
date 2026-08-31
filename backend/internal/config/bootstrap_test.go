package config_test

import (
	"strings"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/config"
)

func TestLoadRequiresSessionSecret(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("SESSION_SECRET", "")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error when SESSION_SECRET is empty")
	}
}

func TestLoadBootstrapRequiresToken(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://ragdesk:local-only@localhost:5432/ragdesk?sslmode=disable")
	t.Setenv("SESSION_SECRET", "test-session-secret-min-16")
	t.Setenv("BOOTSTRAP_TOKEN", "")
	t.Setenv("BOOTSTRAP_ORG_SLUG", "local")
	t.Setenv("BOOTSTRAP_ORG_NAME", "Local")
	t.Setenv("BOOTSTRAP_ADMIN_EMAIL", "admin@local.test")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "long-enough-password")

	_, err := config.LoadBootstrap()
	if err == nil {
		t.Fatal("expected error for missing BOOTSTRAP_TOKEN")
	}
}

func TestLoadBootstrapInvalidSlug(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://ragdesk:local-only@localhost:5432/ragdesk?sslmode=disable")
	t.Setenv("SESSION_SECRET", "test-session-secret-min-16")
	t.Setenv("BOOTSTRAP_TOKEN", "valid-bootstrap-token-min16")
	t.Setenv("BOOTSTRAP_ORG_SLUG", "Invalid_Slug")
	t.Setenv("BOOTSTRAP_ORG_NAME", "Local")
	t.Setenv("BOOTSTRAP_ADMIN_EMAIL", "admin@local.test")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "long-enough-password")

	_, err := config.LoadBootstrap()
	if err == nil {
		t.Fatal("expected error for invalid slug")
	}
	if strings.Contains(err.Error(), "long-enough-password") {
		t.Fatalf("error leaked password: %s", err.Error())
	}
}
