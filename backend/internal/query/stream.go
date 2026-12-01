package query

import (
	"context"
	"time"

	"github.com/google/uuid"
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
	userID := uuid.Nil
	if q.UserID != nil {
		userID = *q.UserID
	}
	retr, err := x.s.retrieve.Retrieve(ctx, retrieval.Request{
		OrgID:    q.OrgID,
		UserID:   userID,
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

	meta := MetaEvent{
		QueryID:            q.ID.String(),
		PromptVersion:      decision.PromptVersion,
		Abstained:          decision.Abstained,
		AnswerabilityScore: decision.AnswerabilityScore,
		ContextCoverage:    decision.ContextCoverage,
		SelectedCount:      decision.SelectedCount,
	}
	if decision.Abstained && decision.Reason != generation.ReasonNone {
		meta.AbstainReason = string(decision.Reason)
	}
	if err := sink.Meta(meta); err != nil {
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
	x.cites = newCitationTracker(decision.CitationIDs, retr.Selected)
	for ev, err := range x.s.llm.Stream(ctx, genReq) {
		if ctx.Err() != nil {
			return errClientGone
		}
		if err != nil {
			if ctx.Err() != nil || isCancel(err) {
				return errClientGone
			}
			return x.failProvider(sink, err)
		}
		if ev.Token != nil {
			if err := x.token(sink, *ev.Token); err != nil {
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
	if err := sink.Done(DoneEvent{
		Status:              StatusCompleted,
		PromptTokens:        x.usage.PromptTokens,
		CompletionTokens:    x.usage.CompletionTokens,
		LatencyMs:           latency,
		AnswerabilityScore:  x.decision.AnswerabilityScore,
		Abstained:           x.abstained,
		CitationCorrectness: rep.Correctness,
		CitationsEmitted:    len(rep.Valid),
		CitationsDiscarded:  len(rep.Invalid) + rep.Malformed,
	}); err != nil {
		return errClientGone
	}
	return nil
}
