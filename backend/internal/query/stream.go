package query

import (
	"context"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

// Stream runs retrieval, assembly, and model output for a query created by Start.
// Every exit goes through one deferred classification, so the row always reaches a terminal state.
func (s *Service) Stream(ctx context.Context, q Query, in RunInput, sink Sink) Summary {
	ctx, span := observability.Start(ctx, "query.stream",
		observability.AttrQueryID.String(q.ID.String()),
		observability.AttrOrgID.String(q.OrgID.String()),
	)
	defer span.End()

	x := s.newSession(q, in, span)
	err := x.run(ctx, sink)
	o := x.classify(ctx, err)
	x.finish(ctx, o)
	return x.summary(o, err)
}

// run is the linear ask flow. It returns nil only when the done event was sent.
func (x *session) run(ctx context.Context, sink Sink) error {
	q := x.q
	queryID := q.ID
	retr, err := x.s.retrieve.Retrieve(ctx, retrieval.Request{
		OrgID:    q.OrgID,
		UserID:   q.UserID,
		Question: q.Question,
		QueryID:  &queryID,
		TopK:     x.in.TopK,
	})
	if err != nil {
		return x.failRetrieval(sink, err)
	}
	x.retr = retr

	_, asmSpan := observability.Start(ctx, "query.assemble")
	decision, err := x.s.assemble.Decide(generation.AssembleInput{
		Question:      q.Question,
		Result:        retr,
		PromptVersion: x.in.PromptVersion,
	})
	observability.End(asmSpan, err)
	if err != nil {
		return x.fail(sink, CodeInternal, "failed to assemble prompt", StatusFailed, err)
	}
	x.decision = decision
	x.abstained = decision.Abstained
	score := decision.AnswerabilityScore
	x.score = &score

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
		return errClientGone
	}

	if decision.Abstained {
		x.span.SetAttributes(observability.AttrAbstainReason.String(string(decision.Reason)))
		if err := x.token(sink, decision.Message); err != nil {
			return err
		}
		return x.done(sink)
	}

	genReq, ok := x.s.assemble.ToGenerateRequest(decision, x.in.MaxTokens)
	if !ok {
		return x.fail(sink, CodeInternal, "unexpected abstain after decide", StatusFailed, nil)
	}
	events, err := x.s.llm.Stream(ctx, genReq)
	if err != nil {
		return x.failProvider(sink, err)
	}

	x.cites = newCitationTracker(decision.CitationIDs, retr.Selected)
	for ev := range events {
		if ctx.Err() != nil {
			return errClientGone
		}
		if ev.Err != nil {
			if ctx.Err() != nil || isCancel(ev.Err) {
				return errClientGone
			}
			return x.failProvider(sink, ev.Err)
		}
		if ev.Token != nil {
			if err := x.token(sink, *ev.Token); err != nil {
				return err
			}
			if err := x.citations(sink); err != nil {
				return err
			}
		}
		if ev.Done != nil {
			x.usage = *ev.Done
		}
	}
	if ctx.Err() != nil {
		return errClientGone
	}
	if err := x.citations(sink); err != nil {
		return err
	}
	return x.done(sink)
}

// failRetrieval keeps invalid_request only for a bad question that slipped past validation.
func (x *session) failRetrieval(sink Sink, err error) error {
	code, msg, status := mapQueryErr(err)
	if (code == CodeInternal || code == CodeInvalidRequest) && providers.KindOf(err) != providers.KindInvalidRequest {
		code, msg = CodeRetrievalFailed, "retrieval failed"
	}
	return x.fail(sink, code, msg, status, err)
}

// done sends the final event. The answer is complete once it has been sent.
func (x *session) done(sink Sink) error {
	rep := x.cites.Report()
	latency := time.Since(x.started).Milliseconds()
	payload := donePayload(StatusCompleted, x.usage.PromptTokens, x.usage.CompletionTokens, latency, x.decision, x.abstained, rep)
	if err := sink.Event("done", payload); err != nil {
		return errClientGone
	}
	return nil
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
