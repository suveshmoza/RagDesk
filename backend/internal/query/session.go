package query

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// errClientGone means the sink could not take another event, or the context ended.
var errClientGone = errors.New("client gone")

// Outcome is the terminal state of one run.
type Outcome struct {
	Status Status
	Code   string
}

// Summary is what a finished run produced. Eval reads it to score a case.
type Summary struct {
	QueryID   uuid.UUID
	Outcome   Outcome
	Retrieval retrieval.Result
	Decision  generation.Decision
	Answer    string
	Usage     llm.Usage
	Citations generation.CitationReport
	Latency   time.Duration
	// Err is the cause that ended the run. It is nil for an answer or an abstain.
	Err error
}

// runFailure is an error the run already reported to the sink. It carries the outcome to store.
type runFailure struct {
	outcome Outcome
	cause   error
}

func (f *runFailure) Error() string { return "query run failed: " + f.outcome.Code }
func (f *runFailure) Unwrap() error { return f.cause }

// session owns the state of one run: the answer so far, usage, decision, and the single finish.
type session struct {
	s       *Service
	q       Query
	in      RunInput
	started time.Time
	span    trace.Span
	info    llm.ModelInfo

	answer    strings.Builder
	usage     llm.Usage
	retr      retrieval.Result
	decision  generation.Decision
	score     *float64
	abstained bool
	cites     *citationTracker
	sawToken  bool
	finished  bool
}

func (s *Service) newSession(q Query, in RunInput, span trace.Span) *session {
	return &session{
		s:       s,
		q:       q,
		in:      in,
		started: time.Now(),
		span:    span,
		info:    s.llm.ModelInfo(),
	}
}

// noteToken records time to first token once.
func (x *session) noteToken() {
	if x.sawToken {
		return
	}
	x.sawToken = true
	observability.DefaultMetrics.QueryTTFT.Observe(time.Since(x.started).Seconds())
}

// token appends text to the answer, emits the token, then any new citations.
func (x *session) token(sink Sink, text string) error {
	x.noteToken()
	x.answer.WriteString(text)
	if err := sink.Token(text); err != nil {
		return errClientGone
	}
	for _, src := range x.cites.Feed(text) {
		if err := sink.Citation(src); err != nil {
			return errClientGone
		}
	}
	return nil
}

// citations flushes any remaining citations after the stream ends.
func (x *session) citations(sink Sink) error {
	for _, src := range x.cites.Update(x.answer.String()) {
		if err := sink.Citation(src); err != nil {
			return errClientGone
		}
	}
	return nil
}

// fail reports a code to the sink and returns the failure for the deferred classification.
func (x *session) fail(sink Sink, code, message string, status Status, cause error) error {
	_ = sink.Error(code, message)
	return &runFailure{outcome: Outcome{Status: status, Code: code}, cause: cause}
}

// failProvider maps a provider error to the SSE code, message, and status.
func (x *session) failProvider(sink Sink, err error) error {
	code, msg, status := mapQueryErr(err)
	return x.fail(sink, code, msg, status, err)
}

// classify turns the run result into the one outcome that gets persisted.
func (x *session) classify(ctx context.Context, err error) Outcome {
	var f *runFailure
	switch {
	case err == nil && ctx.Err() == nil:
		return Outcome{Status: StatusCompleted}
	case errors.As(err, &f):
		return f.outcome
	default:
		return Outcome{Status: StatusCancelled, Code: CodeCancelled}
	}
}

// finish is the only place that persists a terminal state and records metrics. It runs once.
func (x *session) finish(ctx context.Context, o Outcome) {
	if x.finished {
		return
	}
	x.finished = true
	f := Finish{
		Status:             o.Status,
		Answer:             x.answer.String(),
		PromptTokens:       x.usage.PromptTokens,
		CompletionTokens:   x.usage.CompletionTokens,
		ErrorCode:          o.Code,
		AnswerabilityScore: x.score,
		Abstained:          x.abstained,
	}
	outcome := queryOutcome(f)
	observability.DefaultMetrics.ObserveQuery(outcome, time.Since(x.started))
	if outcome == observability.OutcomeError {
		x.span.SetStatus(codes.Error, "error")
	}
	if f.PromptTokens > 0 || f.CompletionTokens > 0 {
		cost := float64(f.PromptTokens)*x.in.CostPromptUSDPer1M/1_000_000 +
			float64(f.CompletionTokens)*x.in.CostCompletionUSDPer1M/1_000_000
		observability.DefaultMetrics.ObserveCost(x.info.Provider, x.info.Model, cost)
	}
	x.s.finish(ctx, x.q.OrgID, x.q.ID, x.started, f)
}

func (x *session) summary(o Outcome, err error) Summary {
	sum := Summary{
		QueryID:   x.q.ID,
		Outcome:   o,
		Retrieval: x.retr,
		Decision:  x.decision,
		Answer:    x.answer.String(),
		Usage:     x.usage,
		Citations: x.cites.Report(),
		Latency:   time.Since(x.started),
	}
	var f *runFailure
	switch {
	case errors.As(err, &f) && f.cause != nil:
		sum.Err = f.cause
	case err != nil:
		sum.Err = err
	case o.Status != StatusCompleted:
		sum.Err = errClientGone
	}
	return sum
}

func isCancel(err error) bool {
	return providers.KindOf(err) == providers.KindCanceled
}

func mapQueryErr(err error) (code, message string, status Status) {
	switch providers.KindOf(err) {
	case providers.KindTimeout:
		return CodeProviderTimeout, "provider timed out", StatusFailed
	case providers.KindCanceled:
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
