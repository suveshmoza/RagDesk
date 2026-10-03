package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/dashboard"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

const (
	defaultKnowledgeGapLimit = 20
	maxKnowledgeGapLimit     = 100
)

func authStack(db *postgres.Store, next http.Handler) http.Handler {
	return Authenticate(db, RequireAuth(next))
}

func handleDashboardSummary(cfg config.Config, db *postgres.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		if db == nil {
			writeInternal(w)
			return
		}
		rng, err := parseDashboardRange(r, cfg)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
			return
		}

		summary, err := db.DashboardLiveSummary(r.Context(), ac.OrgID, rng.From, rng.To)
		if err != nil {
			writeInternal(w)
			return
		}
		fb, err := db.DashboardLiveFeedbackTotals(r.Context(), ac.OrgID, rng.From, rng.To)
		if err != nil {
			writeInternal(w)
			return
		}

		minSample := int64(cfg.Dashboard.MinSample)
		thumbsRate, thumbsOK := dashboard.RateWithMinSample(fb.ThumbsUp, fb.RatedCount, minSample)
		// Abstention rate uses completed live queries as denominator.
		abstainRate, abstainOK := dashboard.RateWithMinSample(summary.AbstainedCount, summary.QueryCompleted, minSample)
		est := dashboard.EstimateCostUSD(
			summary.PromptTokens,
			summary.CompletionTokens,
			cfg.Dashboard.CostPromptUSDPer1M,
			cfg.Dashboard.CostCompletionUSDPer1M,
		)

		writeJSON(w, http.StatusOK, map[string]any{
			"range":        rangeJSON(rng),
			"generated_at": time.Now().UTC().Format(time.RFC3339Nano),
			"min_sample":   cfg.Dashboard.MinSample,
			"privacy": map[string]any{
				"excludes_eval_origin": true,
				"note":                 "Live product analytics only. Offline eval metrics are separate.",
			},
			"query_volume": map[string]any{
				"total":     summary.QueryTotal,
				"completed": summary.QueryCompleted,
				"failed":    summary.QueryFailed,
				"cancelled": summary.QueryCancelled,
				"streaming": summary.QueryStreaming,
				"abstained": summary.AbstainedCount,
				"answered":  summary.AnsweredCount,
			},
			"feedback": map[string]any{
				"rated_count":       fb.RatedCount,
				"thumbs_up":         fb.ThumbsUp,
				"thumbs_down":       fb.ThumbsDown,
				"thumbs_up_rate":    thumbsRate,
				"sufficient_sample": thumbsOK,
			},
			"abstention": map[string]any{
				"completed_count":   summary.QueryCompleted,
				"abstained_count":   summary.AbstainedCount,
				"abstention_rate":   abstainRate,
				"sufficient_sample": abstainOK,
			},
			"latency": latencyJSON(summary),
			"cost_estimate": map[string]any{
				"prompt_tokens":         summary.PromptTokens,
				"completion_tokens":     summary.CompletionTokens,
				"estimated_usd":         est,
				"prompt_usd_per_1m":     cfg.Dashboard.CostPromptUSDPer1M,
				"completion_usd_per_1m": cfg.Dashboard.CostCompletionUSDPer1M,
				"note":                  "Estimate from configured USD/1M rates; local providers typically use 0.",
			},
		})
	})
}

func handleDashboardFeedbackSeries(cfg config.Config, db *postgres.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		if db == nil {
			writeInternal(w)
			return
		}
		rng, err := parseDashboardRange(r, cfg)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
			return
		}

		rows, err := db.DashboardLiveFeedbackSeries(r.Context(), ac.OrgID, rng.From, rng.To, rng.TZ.String())
		if err != nil {
			writeInternal(w)
			return
		}

		minSample := int64(cfg.Dashboard.MinSample)
		points := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			rate, ok := dashboard.RateWithMinSample(row.ThumbsUp, row.RatedCount, minSample)
			points = append(points, map[string]any{
				"bucket_start":      row.BucketStart.UTC().Format(time.RFC3339),
				"rated_count":       row.RatedCount,
				"thumbs_up":         row.ThumbsUp,
				"thumbs_down":       row.ThumbsDown,
				"thumbs_up_rate":    rate,
				"sufficient_sample": ok,
			})
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"range":      rangeJSON(rng),
			"bucket":     "day",
			"min_sample": cfg.Dashboard.MinSample,
			"points":     points,
		})
	})
}

func handleDashboardKnowledgeGaps(cfg config.Config, db *postgres.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		if db == nil {
			writeInternal(w)
			return
		}
		rng, err := parseDashboardRange(r, cfg)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
			return
		}

		limit := defaultKnowledgeGapLimit
		if v := r.URL.Query().Get("limit"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > maxKnowledgeGapLimit {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
				return
			}
			limit = n
		}
		offset := 0
		if v := r.URL.Query().Get("offset"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
				return
			}
			offset = n
		}

		// Fetch one extra row to signal whether another page exists.
		rows, err := db.DashboardLiveKnowledgeGaps(r.Context(), postgres.DashboardLiveKnowledgeGapsParams{
			OrgID:            ac.OrgID,
			FromTs:           rng.From,
			ToTs:             rng.To,
			LowAnswerability: cfg.Dashboard.LowAnswerability,
			RowOffset:        int32(offset),
			RowLimit:         int32(limit + 1),
		})
		if err != nil {
			writeInternal(w)
			return
		}

		hasMore := len(rows) > limit
		if hasMore {
			rows = rows[:limit]
		}

		includeQuestion := ac.Role == auth.RoleAdmin
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			item := map[string]any{
				"fingerprint":       row.Fingerprint,
				"query_count":       row.QueryCount,
				"thumbs_down":       row.ThumbsDown,
				"abstained_count":   row.AbstainedCount,
				"avg_answerability": row.AvgAnswerability,
				"last_seen_at":      row.LastSeenAt.UTC().Format(time.RFC3339Nano),
			}
			if includeQuestion {
				item["example_question"] = row.ExampleQuestion
			}
			items = append(items, item)
		}

		out := map[string]any{
			"range": rangeJSON(rng),
			"items": items,
			"privacy": map[string]any{
				"raw_questions_admin_only": true,
				"note":                     "example_question is omitted for members. Treat question text as sensitive operator data.",
			},
		}
		if hasMore {
			out["next_offset"] = offset + limit
		}
		writeJSON(w, http.StatusOK, out)
	})
}

func parseDashboardRange(r *http.Request, cfg config.Config) (dashboard.Range, error) {
	q := r.URL.Query()
	return dashboard.ParseRange(q.Get("from"), q.Get("to"), q.Get("tz"), time.Now(), cfg.Dashboard.MaxRangeDays)
}

func rangeJSON(rng dashboard.Range) map[string]any {
	return map[string]any{
		"from": rng.From.Format(time.RFC3339Nano),
		"to":   rng.To.Format(time.RFC3339Nano),
		"tz":   rng.TZ.String(),
	}
}

func latencyJSON(summary postgres.DashboardLiveSummaryRow) map[string]any {
	out := map[string]any{
		"sample_count": summary.LatencySampleCount,
	}
	if summary.LatencySampleCount == 0 {
		out["p50_ms"] = nil
		out["p95_ms"] = nil
		out["avg_ms"] = nil
		return out
	}
	out["p50_ms"] = summary.LatencyP50Ms
	out["p95_ms"] = summary.LatencyP95Ms
	out["avg_ms"] = summary.LatencyAvgMs
	return out
}
