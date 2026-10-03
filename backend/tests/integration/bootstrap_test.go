//go:build integration

package integration

import (
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/bootstrap"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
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
	if !auth.VerifyPassword(*user.PasswordHash, cfg.AdminPassword.Value()) {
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

func bootstrapConfig(slug string) config.Bootstrap {
	return config.Bootstrap{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		Session:       config.Secret("integration-session-secret-min-16"),
		Token:         config.Secret("integration-bootstrap-token-min16"),
		OrgSlug:       slug,
		OrgName:       "Bootstrap Test Org",
		AdminEmail:    "admin@" + slug + ".test",
		AdminPassword: config.Secret("integration-admin-password"),
	}
}
