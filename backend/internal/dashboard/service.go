package dashboard

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	defaultGapLimit = 20
	maxGapLimit     = 100
)

type Options struct {
	MinSample              int64
	LowAnswerability       float64
	CostPromptUSDPer1M     float64
	CostCompletionUSDPer1M float64
}

type Service struct {
	opts Options
	repo Repository
}

func NewService(repo Repository, opts Options) *Service {
	if opts.MinSample < 1 {
		opts.MinSample = DefaultMinSample
	}
	return &Service{opts: opts, repo: repo}
}

func (s *Service) Summary(ctx context.Context, orgID uuid.UUID, rng Range) (summaryResponse, error) {
	summary, err := s.repo.LiveSummary(ctx, orgID, rng.From, rng.To)
	if err != nil {
		return summaryResponse{}, err
	}
	totals, err := s.repo.FeedbackTotals(ctx, orgID, rng.From, rng.To)
	if err != nil {
		return summaryResponse{}, err
	}
	thumbsRate, thumbsOK := RateWithMinSample(totals.ThumbsUp, totals.RatedCount, s.opts.MinSample)
	abstainRate, abstainOK := RateWithMinSample(summary.AbstainedCount, summary.QueryCompleted, s.opts.MinSample)
	return summaryResponse{
		Range:       rangeJSON(rng),
		GeneratedAt: time.Now().UTC().Format(time.RFC3339Nano),
		MinSample:   s.opts.MinSample,
		Privacy: summaryPrivacy{
			ExcludesEvalOrigin: true,
			Note:               "Live product analytics only. Offline eval metrics are separate.",
		},
		QueryVolume: volumeResponse{
			Total:     summary.QueryTotal,
			Completed: summary.QueryCompleted,
			Failed:    summary.QueryFailed,
			Cancelled: summary.QueryCancelled,
			Streaming: summary.QueryStreaming,
			Abstained: summary.AbstainedCount,
			Answered:  summary.AnsweredCount,
		},
		Feedback: feedbackResponse{
			RatedCount:       totals.RatedCount,
			ThumbsUp:         totals.ThumbsUp,
			ThumbsDown:       totals.ThumbsDown,
			ThumbsUpRate:     thumbsRate,
			SufficientSample: thumbsOK,
		},
		Abstention: abstainResponse{
			CompletedCount:   summary.QueryCompleted,
			AbstainedCount:   summary.AbstainedCount,
			AbstentionRate:   abstainRate,
			SufficientSample: abstainOK,
		},
		Latency: latencyJSON(summary),
		CostEstimate: costResponse{
			PromptTokens:       summary.PromptTokens,
			CompletionTokens:   summary.CompletionTokens,
			EstimatedUSD:       EstimateCostUSD(summary.PromptTokens, summary.CompletionTokens, s.opts.CostPromptUSDPer1M, s.opts.CostCompletionUSDPer1M),
			PromptUSDPer1M:     s.opts.CostPromptUSDPer1M,
			CompletionUSDPer1M: s.opts.CostCompletionUSDPer1M,
			Note:               "Estimate from configured USD/1M rates; local providers typically use 0.",
		},
	}, nil
}

func (s *Service) FeedbackSeries(ctx context.Context, orgID uuid.UUID, rng Range) (seriesResponse, error) {
	tz := "UTC"
	if rng.TZ != nil {
		tz = rng.TZ.String()
	}
	rows, err := s.repo.FeedbackSeries(ctx, orgID, rng.From, rng.To, tz)
	if err != nil {
		return seriesResponse{}, err
	}
	points := make([]seriesPoint, 0, len(rows))
	for _, row := range rows {
		rate, ok := RateWithMinSample(row.ThumbsUp, row.RatedCount, s.opts.MinSample)
		points = append(points, seriesPoint{
			BucketStart:      row.BucketStart.UTC().Format(time.RFC3339),
			RatedCount:       row.RatedCount,
			ThumbsUp:         row.ThumbsUp,
			ThumbsDown:       row.ThumbsDown,
			ThumbsUpRate:     rate,
			SufficientSample: ok,
		})
	}
	return seriesResponse{
		Range:     rangeJSON(rng),
		Bucket:    "day",
		MinSample: s.opts.MinSample,
		Points:    points,
	}, nil
}

func (s *Service) KnowledgeGaps(ctx context.Context, orgID uuid.UUID, rng Range, limit, offset int, includeExampleQuestion bool) (gapsResponse, error) {
	if limit < 1 || limit > maxGapLimit {
		limit = defaultGapLimit
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.repo.KnowledgeGaps(ctx, orgID, rng.From, rng.To, s.opts.LowAnswerability, offset, limit+1)
	if err != nil {
		return gapsResponse{}, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	items := make([]gapItem, 0, len(rows))
	for _, row := range rows {
		item := gapItem{
			Fingerprint:      row.Fingerprint,
			QueryCount:       row.QueryCount,
			ThumbsDown:       row.ThumbsDown,
			AbstainedCount:   row.AbstainedCount,
			AvgAnswerability: row.AvgAnswerability,
			LastSeenAt:       row.LastSeenAt.UTC().Format(time.RFC3339Nano),
		}
		if includeExampleQuestion {
			question := row.ExampleQuestion
			item.ExampleQuestion = &question
		}
		items = append(items, item)
	}
	out := gapsResponse{
		Range: rangeJSON(rng),
		Items: items,
		Privacy: gapsPrivacy{
			RawQuestionsAdminOnly: true,
			Note:                  "example_question is omitted for members. Treat question text as sensitive operator data.",
		},
	}
	if hasMore {
		next := offset + limit
		out.NextOffset = &next
	}
	return out, nil
}

func rangeJSON(rng Range) rangeResponse {
	tz := "UTC"
	if rng.TZ != nil {
		tz = rng.TZ.String()
	}
	return rangeResponse{
		From: rng.From.UTC().Format(time.RFC3339Nano),
		To:   rng.To.UTC().Format(time.RFC3339Nano),
		TZ:   tz,
	}
}

func latencyJSON(summary Summary) latencyResponse {
	out := latencyResponse{SampleCount: summary.LatencySampleCount}
	if summary.LatencySampleCount == 0 {
		return out
	}
	p50, p95, avg := summary.LatencyP50Ms, summary.LatencyP95Ms, summary.LatencyAvgMs
	out.P50Ms = &p50
	out.P95Ms = &p95
	out.AvgMs = &avg
	return out
}
