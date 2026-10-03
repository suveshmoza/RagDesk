package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

type Bootstrap struct {
	DatabaseURL   string
	Session       Secret
	Token         Secret
	OrgSlug       string
	OrgName       string
	AdminEmail    string
	AdminPassword Secret
}

const (
	minBootstrapTokenLen    = 16
	minBootstrapPasswordLen = 12
)

var bootstrapSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func LoadBootstrap() (Bootstrap, error) {
	cfg := Bootstrap{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		Session:       Secret(os.Getenv("SESSION_SECRET")),
		Token:         Secret(os.Getenv("BOOTSTRAP_TOKEN")),
		OrgSlug:       os.Getenv("BOOTSTRAP_ORG_SLUG"),
		OrgName:       os.Getenv("BOOTSTRAP_ORG_NAME"),
		AdminEmail:    os.Getenv("BOOTSTRAP_ADMIN_EMAIL"),
		AdminPassword: Secret(os.Getenv("BOOTSTRAP_ADMIN_PASSWORD")),
	}
	if err := cfg.Validate(); err != nil {
		return Bootstrap{}, err
	}
	return cfg, nil
}

func (b Bootstrap) Validate() error {
	if strings.TrimSpace(b.DatabaseURL) == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if !b.Session.Set() {
		return fmt.Errorf("SESSION_SECRET is required")
	}
	if len(b.Session.Value()) < minSessionSecretLen {
		return fmt.Errorf("SESSION_SECRET must be at least %d characters", minSessionSecretLen)
	}
	if !b.Token.Set() {
		return fmt.Errorf("BOOTSTRAP_TOKEN is required")
	}
	if len(b.Token.Value()) < minBootstrapTokenLen {
		return fmt.Errorf("BOOTSTRAP_TOKEN must be at least %d characters", minBootstrapTokenLen)
	}
	if strings.TrimSpace(b.OrgSlug) == "" {
		return fmt.Errorf("BOOTSTRAP_ORG_SLUG is required")
	}
	if !bootstrapSlugPattern.MatchString(b.OrgSlug) {
		return fmt.Errorf("BOOTSTRAP_ORG_SLUG must be lowercase letters, digits, and hyphens")
	}
	if strings.TrimSpace(b.OrgName) == "" {
		return fmt.Errorf("BOOTSTRAP_ORG_NAME is required")
	}
	email := strings.TrimSpace(b.AdminEmail)
	if email == "" || !strings.Contains(email, "@") {
		return fmt.Errorf("BOOTSTRAP_ADMIN_EMAIL must be a valid email")
	}
	if !b.AdminPassword.Set() {
		return fmt.Errorf("BOOTSTRAP_ADMIN_PASSWORD is required")
	}
	if len(b.AdminPassword.Value()) < minBootstrapPasswordLen {
		return fmt.Errorf("BOOTSTRAP_ADMIN_PASSWORD must be at least %d characters", minBootstrapPasswordLen)
	}
	return nil
}
