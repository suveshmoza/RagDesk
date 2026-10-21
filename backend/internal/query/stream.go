package query

import (
	"context"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"go.opentelemetry.io/otel/codes"
)

// Stream runs retrieval, assembly, and model output for a query created by Start.
func (s *Service) Stream(ctx context.Context, q Query, in RunInput, sink Sink) {
	started := time.Now()
	ctx, span := observability.Start(ctx, "query.stream",
		observability.AttrQueryID.String(q.ID.String()),
		observability.AttrOrgID.String(q.OrgID.String()),
	)
	defer span.End()
	info := s.llm.ModelInfo()
	var sawToken bool
	noteToken := func() {
		if sawToken {
			return
		}
		sawToken = true
		observability.DefaultMetrics.QueryTTFT.Observe(time.Since(started).Seconds())
	}

	finish := func(f Finish) {
		outcome := queryOutcome(f)
		observability.DefaultMetrics.ObserveQuery(outcome, time.Since(started))
		if outcome == observability.OutcomeError {
			span.SetStatus(codes.Error, "error")
		}
		if f.PromptTokens > 0 || f.CompletionTokens > 0 {
			cost := float64(f.PromptTokens)*in.CostPromptUSDPer1M/1_000_000 +
				float64(f.CompletionTokens)*in.CostCompletionUSDPer1M/1_000_000
			observability.DefaultMetrics.ObserveCost(info.Provider, info.Model, cost)
		}
		s.finish(ctx, q.OrgID, q.ID, started, f)
	}

	emitError := func(code, message string) {
		_ = sink.Event("error", map[string]any{
			"code":    code,
			"message": message,
		})
	}

	queryID := q.ID
	retr, err := s.retrieve.Retrieve(ctx, retrieval.Request{
		OrgID:    q.OrgID,
		UserID:   q.UserID,
		Question: q.Question,
		QueryID:  &queryID,
	})
	if err != nil {
		code, msg, status := mapQueryErr(err)
		if code == CodeInternal || code == CodeInvalidRequest {
			if providers.KindOf(err) != providers.KindInvalidRequest {
				code = CodeRetrievalFailed
				msg = "retrieval failed"
			}
		}
		emitError(code, msg)
		finish(Finish{Status: status, ErrorCode: code})
		return
	}

	_, asmSpan := observability.Start(ctx, "query.assemble")
	decision, err := s.assemble.Decide(generation.AssembleInput{
		Question: q.Question,
		Result:   retr,
	})
	observability.End(asmSpan, err)
	if err != nil {
		emitError(CodeInternal, "failed to assemble prompt")
		finish(Finish{Status: StatusFailed, ErrorCode: CodeInternal})
		return
	}
	score := decision.AnswerabilityScore

	meta := map[string]any{
		"query_id":            q.ID.String(),
		"prompt_version":      decision.PromptVersion,
		"abstained":           decision.Abstained,
		"answerability_score": decision.AnswerabilityScore,
		"context_coverage":    decision.ContextCoverage,
		"selected_count":      decision.SelectedCount,
	}
	if decision.Abstained && decision.Reason != generation.ReasonNone {
		meta["abstain_reason"] = string(decision.Reason)
	}
	if err := sink.Event("meta", meta); err != nil {
		finish(Finish{
			Status:             StatusCancelled,
			ErrorCode:          CodeCancelled,
			AnswerabilityScore: &score,
			Abstained:          decision.Abstained,
		})
		return
	}

	if decision.Abstained {
		span.SetAttributes(observability.AttrAbstainReason.String(string(decision.Reason)))
		noteToken()
		if err := sink.Event("token", map[string]any{"text": decision.Message}); err != nil {
			finish(cancelled(decision.Message, &score, true))
			return
		}
		latency := time.Since(started).Milliseconds()
		if err := sink.Event("done", donePayload(StatusCompleted, 0, 0, latency, decision, true, generation.CitationReport{Correctness: 1})); err != nil {
			finish(cancelled(decision.Message, &score, true))
			return
		}
		finish(Finish{
			Status:             StatusCompleted,
			Answer:             decision.Message,
			AnswerabilityScore: &score,
			Abstained:          true,
		})
		return
	}

	genReq, ok := s.assemble.ToGenerateRequest(decision, in.MaxTokens)
	if !ok {
		emitError(CodeInternal, "unexpected abstain after decide")
		finish(Finish{Status: StatusFailed, ErrorCode: CodeInternal, AnswerabilityScore: &score})
		return
	}

	events, err := s.llm.Stream(ctx, genReq)
	if err != nil {
		code, msg, status := mapQueryErr(err)
		emitError(code, msg)
		finish(Finish{Status: status, ErrorCode: code, AnswerabilityScore: &score})
		return
	}

	cites := newCitationTracker(decision.CitationIDs, retr.Selected)
	var answer strings.Builder
	var usage llm.Usage

	emitNewCitations := func() error {
		for _, src := range cites.Update(answer.String()) {
			if err := sink.Event("citation", src.SSEPayload()); err != nil {
				return err
			}
		}
		return nil
	}

	for ev := range events {
		if ctx.Err() != nil {
			finish(cancelledUsage(answer.String(), usage, &score))
			return
		}
		if ev.Err != nil {
			if ctx.Err() != nil || isCancel(ev.Err) {
				finish(cancelledUsage(answer.String(), usage, &score))
				return
			}
			code, msg, status := mapQueryErr(ev.Err)
			emitError(code, msg)
			finish(Finish{
				Status:             status,
				Answer:             answer.String(),
				PromptTokens:       usage.PromptTokens,
				CompletionTokens:   usage.CompletionTokens,
				ErrorCode:          code,
				AnswerabilityScore: &score,
			})
			return
		}
		if ev.Token != nil {
			noteToken()
			tok := *ev.Token
			answer.WriteString(tok)
			if err := sink.Event("token", map[string]any{"text": tok}); err != nil {
				finish(cancelledUsage(answer.String(), usage, &score))
				return
			}
			if err := emitNewCitations(); err != nil {
				finish(cancelledUsage(answer.String(), usage, &score))
				return
			}
		}
		if ev.Done != nil {
			usage = *ev.Done
		}
	}

	if ctx.Err() != nil {
		finish(cancelledUsage(answer.String(), usage, &score))
		return
	}
	if err := emitNewCitations(); err != nil {
		finish(cancelledUsage(answer.String(), usage, &score))
		return
	}
	rep := cites.Report()
	latency := time.Since(started).Milliseconds()
	if err := sink.Event("done", donePayload(StatusCompleted, usage.PromptTokens, usage.CompletionTokens, latency, decision, false, rep)); err != nil {
		finish(cancelledUsage(answer.String(), usage, &score))
		return
	}
	finish(Finish{
		Status:             StatusCompleted,
		Answer:             answer.String(),
		PromptTokens:       usage.PromptTokens,
		CompletionTokens:   usage.CompletionTokens,
		AnswerabilityScore: &score,
	})
}

func cancelled(answer string, score *float64, abstained bool) Finish {
	return Finish{
		Status:             StatusCancelled,
		Answer:             answer,
		ErrorCode:          CodeCancelled,
		AnswerabilityScore: score,
		Abstained:          abstained,
	}
}

func cancelledUsage(answer string, usage llm.Usage, score *float64) Finish {
	return Finish{
		Status:             StatusCancelled,
		Answer:             answer,
		PromptTokens:       usage.PromptTokens,
		CompletionTokens:   usage.CompletionTokens,
		ErrorCode:          CodeCancelled,
		AnswerabilityScore: score,
	}
}

func donePayload(status string, promptTokens, completionTokens int, latencyMs int64, decision generation.Decision, abstained bool, rep generation.CitationReport) map[string]any {
	return map[string]any{
		"status":               status,
		"prompt_tokens":        promptTokens,
		"completion_tokens":    completionTokens,
		"latency_ms":           latencyMs,
		"answerability_score":  decision.AnswerabilityScore,
		"abstained":            abstained,
		"citation_correctness": rep.Correctness,
		"citations_emitted":    len(rep.Valid),
		"citations_discarded":  len(rep.Invalid) + rep.Malformed,
	}
}

func isCancel(err error) bool {
	kind := providers.KindOf(err)
	return kind == providers.KindCanceled || kind == providers.KindCancelled
}

func mapQueryErr(err error) (code, message, status string) {
	switch providers.KindOf(err) {
	case providers.KindTimeout:
		return CodeProviderTimeout, "provider timed out", StatusFailed
	case providers.KindCanceled, providers.KindCancelled:
		return CodeCancelled, "cancelled", StatusCancelled
	case providers.KindUnavailable, providers.KindRateLimit:
		return CodeProviderUnavailable, "provider unavailable", StatusFailed
	case providers.KindInvalidRequest:
		return CodeInvalidRequest, "invalid request", StatusFailed
	default:
		return CodeInternal, "internal error", StatusFailed
	}
}

func queryOutcome(f Finish) string {
	if f.Status == StatusCancelled {
		return observability.OutcomeCancelled
	}
	if f.Abstained && f.Status == StatusCompleted {
		return observability.OutcomeAbstained
	}
	if f.Status == StatusCompleted {
		return observability.OutcomeAnswered
	}
	return observability.OutcomeError
}
