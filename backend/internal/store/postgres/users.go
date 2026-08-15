package postgres

import (
	"context"

	"github.com/google/uuid"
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

func (s *Store) GetUserByEmail(ctx context.Context, orgID uuid.UUID, email string) (User, error) {
	return mapped(s.q.GetUserByEmail(ctx, sqlc.GetUserByEmailParams{
		OrgID: orgID,
		Email: email,
	}))
}
