package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
)

func (s *Store) DashboardLiveSummary(ctx context.Context, orgID uuid.UUID, from, to time.Time) (DashboardLiveSummaryRow, error) {
	return mapped(s.q.DashboardLiveSummary(ctx, DashboardLiveSummaryParams{
		OrgID:  orgID,
		FromTs: from,
		ToTs:   to,
	}))
}

func (s *Store) DashboardLiveFeedbackTotals(ctx context.Context, orgID uuid.UUID, from, to time.Time) (DashboardLiveFeedbackTotalsRow, error) {
	return mapped(s.q.DashboardLiveFeedbackTotals(ctx, DashboardLiveFeedbackTotalsParams{
		OrgID:  orgID,
		FromTs: from,
		ToTs:   to,
	}))
}

func (s *Store) DashboardLiveFeedbackSeries(ctx context.Context, orgID uuid.UUID, from, to time.Time, tz string) ([]DashboardLiveFeedbackSeriesRow, error) {
	return mapped(s.q.DashboardLiveFeedbackSeries(ctx, DashboardLiveFeedbackSeriesParams{
		OrgID:  orgID,
		FromTs: from,
		ToTs:   to,
		Tz:     tz,
	}))
}

func (s *Store) DashboardLiveKnowledgeGaps(ctx context.Context, arg DashboardLiveKnowledgeGapsParams) ([]DashboardLiveKnowledgeGapsRow, error) {
	return mapped(s.q.DashboardLiveKnowledgeGaps(ctx, arg))
}
