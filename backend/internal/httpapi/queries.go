package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/dashboard"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
	"go.opentelemetry.io/otel/codes"
)

const (
	defaultQueryLimit  = 30
	defaultQueryWindow = time.Minute

	queryOriginLive = "live"

	statusStreaming = "streaming"
	statusCompleted = "completed"
	statusFailed    = "failed"
	statusCancelled = "cancelled"

	errCodeCancelled           = "cancelled"
	errCodeProviderTimeout     = "provider_timeout"
	errCodeProviderUnavailable = "provider_unavailable"
	errCodeRetrievalFailed     = "retrieval_failed"
	errCodeInternal            = "internal"
	errCodeInvalidRequest      = "invalid_request"
)

// QueryPipeline wires retrieval + generation for POST /api/v1/queries.
// Nil pipeline → endpoint returns 503.
type QueryPipeline struct {
	Retrieve *retrieval.Service
	Assemble *generation.Assembler
	LLM      llm.Client
}

type createQueryBody struct {
	Question string `json:"question"`
}

func authMutatingStack(db *postgres.Store, next http.Handler) http.Handler {
	return Authenticate(db, RequireAuth(RequireCSRF(next)))
}

func handleCreateQuery(cfg config.Config, log *slog.Logger, db *postgres.Store, pipeline *QueryPipeline, limiter *loginLimiter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		if limiter != nil && !limiter.Allow(ac.UserID.String()) {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "too many requests"})
			return
		}
		if db == nil || pipeline == nil || pipeline.Retrieve == nil || pipeline.Assemble == nil || pipeline.LLM == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "query pipeline unavailable"})
			return
		}

		var body createQueryBody
		dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			writeMalformed(w)
			return
		}
		question, err := retrieval.ValidateQuestion(body.Question, cfg.Retrieval.MaxQuestionChars)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
			return
		}

		info := pipeline.LLM.ModelInfo()
		promptVersion := strings.TrimSpace(cfg.Generation.PromptVersion)
		if promptVersion == "" {
			promptVersion = generation.DefaultPromptVersion
		}

		qrow, err := db.CreateQuery(r.Context(), postgres.CreateQueryParams{
			OrgID:               ac.OrgID,
			UserID:              ac.UserID,
			Origin:              queryOriginLive,
			Question:            question,
			Status:              statusStreaming,
			LlmProvider:         info.Provider,
			LlmModel:            info.Model,
			PromptVersion:       promptVersion,
			QuestionFingerprint: dashboard.QuestionFingerprint(question),
		})
		if err != nil {
			if log != nil {
				log.ErrorContext(r.Context(), "create query", "err", err, "org_id", ac.OrgID.String(), "request_id", RequestIDFromContext(r.Context()))
			}
			writeInternal(w)
			return
		}

		sse, err := newSSEWriter(w)
		if err != nil {
			_ = finishQuerySafe(context.Background(), db, qrow.ID, ac.OrgID, finishArgs{
				status:    statusFailed,
				errorCode: errCodeInternal,
				started:   time.Now(),
			})
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "streaming unsupported"})
			return
		}

		runQueryStream(r.Context(), cfg, log, db, pipeline, sse, ac, qrow, question)
	})
}

type finishArgs struct {
	status             string
	answer             string
	promptTokens       int
	completionTokens   int
	answerabilityScore *float64
	errorCode          string
	abstained          bool
	started            time.Time
}

func finishQuerySafe(ctx context.Context, db *postgres.Store, queryID, orgID uuid.UUID, a finishArgs) error {
	if db == nil {
		return nil
	}
	latency := int32(time.Since(a.started).Milliseconds())
	var answer *string
	if a.answer != "" {
		answer = &a.answer
	}
	var errCode *string
	if a.errorCode != "" {
		errCode = &a.errorCode
	}
	err := db.FinishQuery(ctx, postgres.FinishQueryParams{
		OrgID:              orgID,
		ID:                 queryID,
		Status:             a.status,
		Answer:             answer,
		PromptTokens:       int32(a.promptTokens),
		CompletionTokens:   int32(a.completionTokens),
		LatencyMs:          &latency,
		AnswerabilityScore: a.answerabilityScore,
		ErrorCode:          errCode,
		Abstained:          a.abstained,
	})
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	return nil
}

func runQueryStream(
	ctx context.Context,
	cfg config.Config,
	log *slog.Logger,
	db *postgres.Store,
	pipeline *QueryPipeline,
	sse *sseWriter,
	ac auth.Context,
	qrow postgres.Query,
	question string,
) {
	started := time.Now()
	qid := qrow.ID
	orgID := ac.OrgID
	ctx, span := observability.Start(ctx, "query.stream",
		observability.AttrQueryID.String(qid.String()),
		observability.AttrOrgID.String(orgID.String()),
	)
	defer span.End()
	info := pipeline.LLM.ModelInfo()
	var sawToken bool
	noteToken := func() {
		if sawToken {
			return
		}
		sawToken = true
		observability.DefaultMetrics.QueryTTFT.Observe(time.Since(started).Seconds())
	}

	finish := func(a finishArgs) {
		a.started = started
		outcome := queryOutcome(a)
		observability.DefaultMetrics.ObserveQuery(outcome, time.Since(started))
		if outcome == observability.OutcomeError {
			span.SetStatus(codes.Error, "error")
		}
		if a.promptTokens > 0 || a.completionTokens > 0 {
			cost := float64(a.promptTokens)*cfg.Dashboard.CostPromptUSDPer1M/1_000_000 +
				float64(a.completionTokens)*cfg.Dashboard.CostCompletionUSDPer1M/1_000_000
			observability.DefaultMetrics.ObserveCost(info.Provider, info.Model, cost)
		}
		bg, cancel := observability.Detach(ctx, 5*time.Second)
		defer cancel()
		if err := finishQuerySafe(bg, db, qid, orgID, a); err != nil && log != nil {
			log.ErrorContext(bg, "finish query", "err", err, "query_id", qid.String(), "org_id", orgID.String(), "request_id", RequestIDFromContext(ctx))
		}
	}

	emitError := func(code, message string) {
		_ = sse.Event("error", map[string]any{
			"code":    code,
			"message": message,
		})
	}

	queryID := qid
	retr, err := pipeline.Retrieve.Retrieve(ctx, retrieval.Request{
		OrgID:    orgID,
		UserID:   ac.UserID,
		Question: question,
		QueryID:  &queryID,
	})
	if err != nil {
		code, msg, status := mapQueryErr(err)
		if code == errCodeInternal || code == errCodeInvalidRequest {
			// Keep invalid_request for bad questions that slipped past; otherwise retrieval.
			if providers.KindOf(err) != providers.KindInvalidRequest {
				code = errCodeRetrievalFailed
				msg = "retrieval failed"
			}
		}
		emitError(code, msg)
		finish(finishArgs{status: status, errorCode: code})
		return
	}

	_, asmSpan := observability.Start(ctx, "query.assemble")
	decision, err := pipeline.Assemble.Decide(generation.AssembleInput{
		Question: question,
		Result:   retr,
	})
	observability.End(asmSpan, err)
	if err != nil {
		emitError(errCodeInternal, "failed to assemble prompt")
		finish(finishArgs{status: statusFailed, errorCode: errCodeInternal})
		return
	}
	score := decision.AnswerabilityScore

	meta := map[string]any{
		"query_id":            qid.String(),
		"prompt_version":      decision.PromptVersion,
		"abstained":           decision.Abstained,
		"answerability_score": decision.AnswerabilityScore,
		"context_coverage":    decision.ContextCoverage,
		"selected_count":      decision.SelectedCount,
	}
	if decision.Abstained && decision.Reason != generation.ReasonNone {
		meta["abstain_reason"] = string(decision.Reason)
	}
	if err := sse.Event("meta", meta); err != nil {
		finish(finishArgs{
			status:             statusCancelled,
			errorCode:          errCodeCancelled,
			answerabilityScore: &score,
			abstained:          decision.Abstained,
		})
		return
	}

	if decision.Abstained {
		span.SetAttributes(observability.AttrAbstainReason.String(string(decision.Reason)))
		noteToken()
		if err := sse.Event("token", map[string]any{"text": decision.Message}); err != nil {
			finish(finishArgs{
				status:             statusCancelled,
				answer:             decision.Message,
				errorCode:          errCodeCancelled,
				answerabilityScore: &score,
				abstained:          true,
			})
			return
		}
		latency := time.Since(started).Milliseconds()
		if err := sse.Event("done", map[string]any{
			"status":               statusCompleted,
			"prompt_tokens":        0,
			"completion_tokens":    0,
			"latency_ms":           latency,
			"answerability_score":  decision.AnswerabilityScore,
			"abstained":            true,
			"citation_correctness": 1.0,
			"citations_emitted":    0,
			"citations_discarded":  0,
		}); err != nil {
			finish(finishArgs{
				status:             statusCancelled,
				answer:             decision.Message,
				errorCode:          errCodeCancelled,
				answerabilityScore: &score,
				abstained:          true,
			})
			return
		}
		finish(finishArgs{
			status:             statusCompleted,
			answer:             decision.Message,
			answerabilityScore: &score,
			abstained:          true,
		})
		return
	}

	genReq, ok := pipeline.Assemble.ToGenerateRequest(decision, cfg.Generation.MaxTokens)
	if !ok {
		emitError(errCodeInternal, "unexpected abstain after decide")
		finish(finishArgs{status: statusFailed, errorCode: errCodeInternal, answerabilityScore: &score})
		return
	}

	events, err := pipeline.LLM.Stream(ctx, genReq)
	if err != nil {
		code, msg, status := mapQueryErr(err)
		emitError(code, msg)
		finish(finishArgs{status: status, errorCode: code, answerabilityScore: &score})
		return
	}

	cites := newCitationTracker(decision.CitationIDs, retr.Selected)
	var answer strings.Builder
	var usage llm.Usage

	emitNewCitations := func() error {
		for _, src := range cites.Update(answer.String()) {
			if err := sse.Event("citation", src.SSEPayload()); err != nil {
				return err
			}
		}
		return nil
	}

	for ev := range events {
		if ctx.Err() != nil {
			finish(finishArgs{
				status:             statusCancelled,
				answer:             answer.String(),
				promptTokens:       usage.PromptTokens,
				completionTokens:   usage.CompletionTokens,
				errorCode:          errCodeCancelled,
				answerabilityScore: &score,
			})
			return
		}
		if ev.Err != nil {
			if ctx.Err() != nil {
				finish(finishArgs{
					status:             statusCancelled,
					answer:             answer.String(),
					promptTokens:       usage.PromptTokens,
					completionTokens:   usage.CompletionTokens,
					errorCode:          errCodeCancelled,
					answerabilityScore: &score,
				})
				return
			}
			code, msg, status := mapQueryErr(ev.Err)
			if status == statusCancelled || providers.KindOf(ev.Err) == providers.KindCanceled || providers.KindOf(ev.Err) == providers.KindCancelled {
				finish(finishArgs{
					status:             statusCancelled,
					answer:             answer.String(),
					promptTokens:       usage.PromptTokens,
					completionTokens:   usage.CompletionTokens,
					errorCode:          errCodeCancelled,
					answerabilityScore: &score,
				})
				return
			}
			emitError(code, msg)
			finish(finishArgs{
				status:             status,
				answer:             answer.String(),
				promptTokens:       usage.PromptTokens,
				completionTokens:   usage.CompletionTokens,
				errorCode:          code,
				answerabilityScore: &score,
			})
			return
		}
		if ev.Token != nil {
			noteToken()
			tok := *ev.Token
			answer.WriteString(tok)
			if err := sse.Event("token", map[string]any{"text": tok}); err != nil {
				finish(finishArgs{
					status:             statusCancelled,
					answer:             answer.String(),
					promptTokens:       usage.PromptTokens,
					completionTokens:   usage.CompletionTokens,
					errorCode:          errCodeCancelled,
					answerabilityScore: &score,
				})
				return
			}
			if err := emitNewCitations(); err != nil {
				finish(finishArgs{
					status:             statusCancelled,
					answer:             answer.String(),
					promptTokens:       usage.PromptTokens,
					completionTokens:   usage.CompletionTokens,
					errorCode:          errCodeCancelled,
					answerabilityScore: &score,
				})
				return
			}
		}
		if ev.Done != nil {
			usage = *ev.Done
		}
	}

	if ctx.Err() != nil {
		finish(finishArgs{
			status:             statusCancelled,
			answer:             answer.String(),
			promptTokens:       usage.PromptTokens,
			completionTokens:   usage.CompletionTokens,
			errorCode:          errCodeCancelled,
			answerabilityScore: &score,
		})
		return
	}

	latency := time.Since(started).Milliseconds()
	// Final pass in case the last tokens completed a cite marker.
	if err := emitNewCitations(); err != nil {
		finish(finishArgs{
			status:             statusCancelled,
			answer:             answer.String(),
			promptTokens:       usage.PromptTokens,
			completionTokens:   usage.CompletionTokens,
			errorCode:          errCodeCancelled,
			answerabilityScore: &score,
		})
		return
	}
	rep := cites.Report()
	if err := sse.Event("done", map[string]any{
		"status":               statusCompleted,
		"prompt_tokens":        usage.PromptTokens,
		"completion_tokens":    usage.CompletionTokens,
		"latency_ms":           latency,
		"answerability_score":  decision.AnswerabilityScore,
		"abstained":            false,
		"citation_correctness": rep.Correctness,
		"citations_emitted":    len(rep.Valid),
		"citations_discarded":  len(rep.Invalid) + rep.Malformed,
	}); err != nil {
		finish(finishArgs{
			status:             statusCancelled,
			answer:             answer.String(),
			promptTokens:       usage.PromptTokens,
			completionTokens:   usage.CompletionTokens,
			errorCode:          errCodeCancelled,
			answerabilityScore: &score,
		})
		return
	}
	finish(finishArgs{
		status:             statusCompleted,
		answer:             answer.String(),
		promptTokens:       usage.PromptTokens,
		completionTokens:   usage.CompletionTokens,
		answerabilityScore: &score,
	})
}

func mapQueryErr(err error) (code, message, status string) {
	switch providers.KindOf(err) {
	case providers.KindTimeout:
		return errCodeProviderTimeout, "provider timed out", statusFailed
	case providers.KindCanceled, providers.KindCancelled:
		return errCodeCancelled, "cancelled", statusCancelled
	case providers.KindUnavailable, providers.KindRateLimit:
		return errCodeProviderUnavailable, "provider unavailable", statusFailed
	case providers.KindInvalidRequest:
		return errCodeInvalidRequest, "invalid request", statusFailed
	default:
		return errCodeInternal, "internal error", statusFailed
	}
}

func queryOutcome(a finishArgs) string {
	if a.status == statusCancelled {
		return observability.OutcomeCancelled
	}
	if a.abstained && a.status == statusCompleted {
		return observability.OutcomeAbstained
	}
	if a.status == statusCompleted {
		return observability.OutcomeAnswered
	}
	return observability.OutcomeError
}
