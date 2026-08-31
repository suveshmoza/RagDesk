//go:build integration

package integration

import (
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/bootstrap"
	"github.com/suveshmoza/ragdesk/backend/internal/config"
)

func TestBootstrapCreatesAdmin(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	if err := s.ResetBootstrapState(c); err != nil {
		t.Fatalf("reset: %v", err)
	}

	slug := "bootstrap-" + uuid.NewString()[:8]
	cfg := bootstrapConfig(slug)
	result, err := bootstrap.Run(c, s, cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.OrgSlug != cfg.OrgSlug {
		t.Fatalf("org slug %s", result.OrgSlug)
	}

	org, err := s.GetOrganizationBySlug(c, cfg.OrgSlug)
	if err != nil {
		t.Fatalf("GetOrganizationBySlug: %v", err)
	}
	user, err := s.GetUserByEmail(c, org.ID, cfg.AdminEmail)
	if err != nil {
		t.Fatalf("GetUserByEmail: %v", err)
	}
	if user.PasswordHash == nil || *user.PasswordHash == "" {
		t.Fatal("expected password_hash to be set")
	}
	if !auth.VerifyPassword(*user.PasswordHash, cfg.AdminPassword) {
		t.Fatal("stored hash does not verify")
	}
}

func TestBootstrapReplayFails(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	if err := s.ResetBootstrapState(c); err != nil {
		t.Fatalf("reset: %v", err)
	}

	cfg := bootstrapConfig("replay-" + uuid.NewString()[:8])
	if _, err := bootstrap.Run(c, s, cfg); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	_, err := bootstrap.Run(c, s, cfg)
	if !errors.Is(err, bootstrap.ErrAlreadyBootstrapped) {
		t.Fatalf("second Run: %v", err)
	}
}

func TestBootstrapFailsWhenAdminExists(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	seedOrgAdmin(t, s, "existing-"+uuid.NewString()[:8])

	cfg := bootstrapConfig("blocked-" + uuid.NewString()[:8])
	_, err := bootstrap.Run(c, s, cfg)
	if !errors.Is(err, bootstrap.ErrAlreadyBootstrapped) {
		t.Fatalf("Run: %v", err)
	}
}

func bootstrapConfig(slug string) config.BootstrapConfig {
	return config.BootstrapConfig{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		SessionSecret: "integration-session-secret-min-16",
		Token:         "integration-bootstrap-token-min16",
		OrgSlug:       slug,
		OrgName:       "Bootstrap Test Org",
		AdminEmail:    "admin@" + slug + ".test",
		AdminPassword: "integration-admin-password",
	}
}
