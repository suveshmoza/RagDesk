package bootstrap

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

const adminRole = "admin"

var (
	ErrAlreadyBootstrapped = errors.New("bootstrap already completed")
)

// Result is returned after a successful bootstrap run.
type Result struct {
	OrgID      uuid.UUID
	OrgSlug    string
	AdminEmail string
}

// Run creates the first organization and admin user when none exist.
// BOOTSTRAP_TOKEN is required by config as an operator acknowledgement; anyone
// with DATABASE_URL can already mutate the database, so it is not a secret gate.
func Run(ctx context.Context, s *postgres.Store, cfg config.Bootstrap) (Result, error) {
	if err := cfg.Validate(); err != nil {
		return Result{}, err
	}

	hash, err := auth.HashPassword(cfg.AdminPassword.Value())
	if err != nil {
		return Result{}, fmt.Errorf("hash password: %w", err)
	}

	var result Result
	err = s.InTx(ctx, func(tx *postgres.Store) error {
		// Serialize concurrent bootstraps; unique org slug is a second guard.
		if err := tx.AcquireBootstrapLock(ctx); err != nil {
			return err
		}
		n, err := tx.CountUsersByRole(ctx, adminRole)
		if err != nil {
			return err
		}
		if n > 0 {
			return ErrAlreadyBootstrapped
		}
		org, err := tx.CreateOrganization(ctx, cfg.OrgSlug, cfg.OrgName)
		if err != nil {
			return err
		}
		user, err := tx.CreateUser(ctx, org.ID, cfg.AdminEmail, adminRole, &hash)
		if err != nil {
			return err
		}
		result = Result{
			OrgID:      org.ID,
			OrgSlug:    org.Slug,
			AdminEmail: user.Email,
		}
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return result, nil
}
