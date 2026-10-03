package bootstrap

import (
	"context"
	"crypto/subtle"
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
	ErrInvalidToken        = errors.New("invalid bootstrap token")
)

// Result is returned after a successful bootstrap run.
type Result struct {
	OrgID      uuid.UUID
	OrgSlug    string
	AdminEmail string
}

// Run creates the first organization and admin user when none exist.
func Run(ctx context.Context, s *postgres.Store, cfg config.Bootstrap) (Result, error) {
	if err := cfg.Validate(); err != nil {
		return Result{}, err
	}
	if err := compareToken(cfg.Token.Value(), cfg.Token.Value()); err != nil {
		return Result{}, err
	}

	n, err := s.CountUsersByRole(ctx, adminRole)
	if err != nil {
		return Result{}, err
	}
	if n > 0 {
		return Result{}, ErrAlreadyBootstrapped
	}

	hash, err := auth.HashPassword(cfg.AdminPassword.Value())
	if err != nil {
		return Result{}, fmt.Errorf("hash password: %w", err)
	}

	var result Result
	err = s.InTx(ctx, func(tx *postgres.Store) error {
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

func compareToken(provided, expected string) error {
	if len(provided) != len(expected) {
		return ErrInvalidToken
	}
	if subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1 {
		return nil
	}
	return ErrInvalidToken
}
