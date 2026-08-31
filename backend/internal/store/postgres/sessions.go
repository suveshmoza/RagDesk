package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

func (s *Store) CreateSession(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (Session, error) {
	return mapped(s.q.CreateSession(ctx, sqlc.CreateSessionParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}))
}

func (s *Store) GetSessionByTokenHash(ctx context.Context, tokenHash string) (Session, error) {
	return mapped(s.q.GetSessionByTokenHash(ctx, tokenHash))
}

func (s *Store) GetSessionWithUser(ctx context.Context, tokenHash string) (SessionWithUser, error) {
	return mapped(s.q.GetSessionWithUser(ctx, tokenHash))
}

func (s *Store) DeleteSession(ctx context.Context, id uuid.UUID) error {
	return store.MapError(s.q.DeleteSession(ctx, id))
}

func (s *Store) DeleteSessionByTokenHash(ctx context.Context, tokenHash string) error {
	return store.MapError(s.q.DeleteSessionByTokenHash(ctx, tokenHash))
}
