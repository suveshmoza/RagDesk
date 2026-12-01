package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

func (s *Store) CreateUser(ctx context.Context, orgID uuid.UUID, email, role string, passwordHash *string) (User, error) {
	return mapped(s.q.CreateUser(ctx, sqlc.CreateUserParams{
		OrgID:        orgID,
		Email:        email,
		Role:         role,
		PasswordHash: passwordHash,
	}))
}

func (s *Store) GetUserByID(ctx context.Context, orgID, userID uuid.UUID) (User, error) {
	return mapped(s.q.GetUserByID(ctx, sqlc.GetUserByIDParams{
		OrgID: orgID,
		ID:    userID,
	}))
}

func (s *Store) GetAnyUserByOrg(ctx context.Context, orgID uuid.UUID) (User, error) {
	return mapped(s.q.GetAnyUserByOrg(ctx, orgID))
}

func (s *Store) GetUserByEmail(ctx context.Context, orgID uuid.UUID, email string) (User, error) {
	return mapped(s.q.GetUserByEmail(ctx, sqlc.GetUserByEmailParams{
		OrgID: orgID,
		Email: email,
	}))
}

func (s *Store) CountUsersByRole(ctx context.Context, role string) (int64, error) {
	n, err := s.q.CountUsersByRole(ctx, role)
	if err != nil {
		return 0, store.MapError(err)
	}
	return n, nil
}

// AcquireBootstrapLock takes a transaction-scoped advisory lock so concurrent
// bootstrap runs serialize on the admin-exists check. Must be called inside InTx.
func (s *Store) AcquireBootstrapLock(ctx context.Context) error {
	const bootstrapLockKey int64 = 0x7261676465736b // "ragdesk"
	if err := s.q.AcquireAdvisoryXactLock(ctx, bootstrapLockKey); err != nil {
		return store.MapError(err)
	}
	return nil
}

// ResetBootstrapState removes organizations and users (integration tests only).
func (s *Store) ResetBootstrapState(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `TRUNCATE sessions, users, organizations RESTART IDENTITY CASCADE`)
	return store.MapError(err)
}
