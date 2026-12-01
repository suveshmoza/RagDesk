package dashboardrepo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/dashboard"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

type DashboardRepository struct {
	queries *sqlc.Queries
}

func NewDashboardRepository(queries *sqlc.Queries) *DashboardRepository {
	return &DashboardRepository{queries: queries}
}

var _ dashboard.Repository = (*DashboardRepository)(nil)

func (r *DashboardRepository) LiveSummary(ctx context.Context, orgID uuid.UUID, from, to time.Time) (dashboard.Summary, error) {
	row, err := r.queries.DashboardLiveSummary(ctx, sqlc.DashboardLiveSummaryParams{
		OrgID:  orgID,
		FromTs: from,
		ToTs:   to,
	})
	if err != nil {
		return dashboard.Summary{}, mapErr(err)
	}
	return dashboard.Summary{
		QueryTotal:         row.QueryTotal,
		QueryCompleted:     row.QueryCompleted,
		QueryFailed:        row.QueryFailed,
		QueryCancelled:     row.QueryCancelled,
		QueryStreaming:     row.QueryStreaming,
		AbstainedCount:     row.AbstainedCount,
		AnsweredCount:      row.AnsweredCount,
		PromptTokens:       row.PromptTokens,
		CompletionTokens:   row.CompletionTokens,
		LatencySampleCount: row.LatencySampleCount,
		LatencyP50Ms:       row.LatencyP50Ms,
		LatencyP95Ms:       row.LatencyP95Ms,
		LatencyAvgMs:       row.LatencyAvgMs,
	}, nil
}

func (r *DashboardRepository) FeedbackTotals(ctx context.Context, orgID uuid.UUID, from, to time.Time) (dashboard.FeedbackTotals, error) {
	row, err := r.queries.DashboardLiveFeedbackTotals(ctx, sqlc.DashboardLiveFeedbackTotalsParams{
		OrgID:  orgID,
		FromTs: from,
		ToTs:   to,
	})
	if err != nil {
		return dashboard.FeedbackTotals{}, mapErr(err)
	}
	return dashboard.FeedbackTotals{
		RatedCount: row.RatedCount,
		ThumbsUp:   row.ThumbsUp,
		ThumbsDown: row.ThumbsDown,
	}, nil
}

func (r *DashboardRepository) FeedbackSeries(ctx context.Context, orgID uuid.UUID, from, to time.Time, tz string) ([]dashboard.FeedbackBucket, error) {
	rows, err := r.queries.DashboardLiveFeedbackSeries(ctx, sqlc.DashboardLiveFeedbackSeriesParams{
		Tz:     tz,
		OrgID:  orgID,
		FromTs: from,
		ToTs:   to,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]dashboard.FeedbackBucket, len(rows))
	for i, row := range rows {
		out[i] = dashboard.FeedbackBucket{
			BucketStart: row.BucketStart,
			RatedCount:  row.RatedCount,
			ThumbsUp:    row.ThumbsUp,
			ThumbsDown:  row.ThumbsDown,
		}
	}
	return out, nil
}

func (r *DashboardRepository) KnowledgeGaps(ctx context.Context, orgID uuid.UUID, from, to time.Time, lowAnswerability float64, offset, limit int) ([]dashboard.Gap, error) {
	rows, err := r.queries.DashboardLiveKnowledgeGaps(ctx, sqlc.DashboardLiveKnowledgeGapsParams{
		OrgID:            orgID,
		FromTs:           from,
		ToTs:             to,
		LowAnswerability: lowAnswerability,
		RowOffset:        int32(offset),
		RowLimit:         int32(limit),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]dashboard.Gap, len(rows))
	for i, row := range rows {
		out[i] = dashboard.Gap{
			Fingerprint:      row.Fingerprint,
			QueryCount:       row.QueryCount,
			ThumbsDown:       row.ThumbsDown,
			AbstainedCount:   row.AbstainedCount,
			AvgAnswerability: row.AvgAnswerability,
			LastSeenAt:       row.LastSeenAt,
			ExampleQuestion:  row.ExampleQuestion,
		}
	}
	return out, nil
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	return errors.New("database error")
}
