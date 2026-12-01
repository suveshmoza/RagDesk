package feedback

import (
	"context"

	"github.com/google/uuid"
)

// Repository stores one rating per user per query.
// QueryInOrg returns ErrQueryNotFound when the query is missing or belongs to another org.
type Repository interface {
	QueryInOrg(ctx context.Context, orgID, queryID uuid.UUID) error
	Upsert(ctx context.Context, queryID, userID uuid.UUID, rating int, comment *string) (Feedback, error)
}
