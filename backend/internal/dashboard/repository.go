package dashboard

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Repository reads live-query aggregates for one organization.
// Every window is half-open [from, to).
type Repository interface {
	LiveSummary(ctx context.Context, orgID uuid.UUID, from, to time.Time) (Summary, error)
	FeedbackTotals(ctx context.Context, orgID uuid.UUID, from, to time.Time) (FeedbackTotals, error)
	FeedbackSeries(ctx context.Context, orgID uuid.UUID, from, to time.Time, tz string) ([]FeedbackBucket, error)
	KnowledgeGaps(ctx context.Context, orgID uuid.UUID, from, to time.Time, lowAnswerability float64, offset, limit int) ([]Gap, error)
}
