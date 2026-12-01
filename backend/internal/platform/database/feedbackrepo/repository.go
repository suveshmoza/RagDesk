package feedbackrepo

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/suveshmoza/ragdesk/backend/internal/feedback"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

type FeedbackRepository struct {
	queries *sqlc.Queries
}

func NewFeedbackRepository(queries *sqlc.Queries) *FeedbackRepository {
	return &FeedbackRepository{queries: queries}
}

var _ feedback.Repository = (*FeedbackRepository)(nil)

func (r *FeedbackRepository) QueryInOrg(ctx context.Context, orgID, queryID uuid.UUID) error {
	_, err := r.queries.GetQuery(ctx, sqlc.GetQueryParams{
		OrgID: orgID,
		ID:    queryID,
	})
	if err != nil {
		return mapErr(err)
	}
	return nil
}

func (r *FeedbackRepository) Upsert(ctx context.Context, queryID, userID uuid.UUID, rating int, comment *string) (feedback.Feedback, error) {
	row, err := r.queries.UpsertFeedback(ctx, sqlc.UpsertFeedbackParams{
		QueryID: queryID,
		UserID:  userID,
		Rating:  int16(rating),
		Comment: comment,
	})
	if err != nil {
		return feedback.Feedback{}, mapErr(err)
	}
	return toFeedback(row), nil
}

func toFeedback(row sqlc.Feedback) feedback.Feedback {
	comment := ""
	if row.Comment != nil {
		comment = *row.Comment
	}
	return feedback.Feedback{
		QueryID: row.QueryID,
		UserID:  row.UserID,
		Rating:  int(row.Rating),
		Comment: comment,
	}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return feedback.ErrQueryNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return feedback.ErrQueryNotFound
	}
	return errors.New("database error")
}
