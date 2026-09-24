package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

func (s *Store) UpsertFeedback(ctx context.Context, arg UpsertFeedbackParams) (Feedback, error) {
	return mapped(s.q.UpsertFeedback(ctx, arg))
}

func (s *Store) GetFeedback(ctx context.Context, queryID, userID uuid.UUID) (Feedback, error) {
	return mapped(s.q.GetFeedback(ctx, sqlc.GetFeedbackParams{
		QueryID: queryID,
		UserID:  userID,
	}))
}
