package query

import (
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/sse"
)

// MetaEvent is the first SSE payload after retrieval/assembly.
type MetaEvent struct {
	QueryID            string
	PromptVersion      string
	Abstained          bool
	AbstainReason      string
	AnswerabilityScore float64
	ContextCoverage    float64
	SelectedCount      int
}

// DoneEvent is the terminal success payload.
type DoneEvent struct {
	Status              Status
	PromptTokens        int
	CompletionTokens    int
	LatencyMs           int64
	AnswerabilityScore  float64
	Abstained           bool
	CitationCorrectness float64
	CitationsEmitted    int
	CitationsDiscarded  int
}

// Sink receives typed stream events. SSE and eval each supply their own sink.
type Sink interface {
	Meta(MetaEvent) error
	Token(string) error
	Citation(generation.TrustedSource) error
	Done(DoneEvent) error
	Error(code, message string) error
}

// DiscardSink drops every event. Eval uses it because it reads the Summary instead.
type DiscardSink struct{}

func (DiscardSink) Meta(MetaEvent) error                      { return nil }
func (DiscardSink) Token(string) error                        { return nil }
func (DiscardSink) Citation(generation.TrustedSource) error   { return nil }
func (DiscardSink) Done(DoneEvent) error                      { return nil }
func (DiscardSink) Error(string, string) error                { return nil }

// SSESink adapts an SSEWriter to Sink.
type SSESink struct {
	W *sse.SSEWriter
}

func (s SSESink) Meta(m MetaEvent) error {
	payload := map[string]any{
		"query_id":            m.QueryID,
		"prompt_version":      m.PromptVersion,
		"abstained":           m.Abstained,
		"answerability_score": m.AnswerabilityScore,
		"context_coverage":    m.ContextCoverage,
		"selected_count":      m.SelectedCount,
	}
	if m.Abstained && m.AbstainReason != "" {
		payload["abstain_reason"] = m.AbstainReason
	}
	return s.W.Event("meta", payload)
}

func (s SSESink) Token(text string) error {
	return s.W.Event("token", map[string]any{"text": text})
}

func (s SSESink) Citation(src generation.TrustedSource) error {
	return s.W.Event("citation", src.SSEPayload())
}

func (s SSESink) Done(d DoneEvent) error {
	return s.W.Event("done", map[string]any{
		"status":               d.Status,
		"prompt_tokens":        d.PromptTokens,
		"completion_tokens":    d.CompletionTokens,
		"latency_ms":           d.LatencyMs,
		"answerability_score":  d.AnswerabilityScore,
		"abstained":            d.Abstained,
		"citation_correctness": d.CitationCorrectness,
		"citations_emitted":    d.CitationsEmitted,
		"citations_discarded":  d.CitationsDiscarded,
	})
}

func (s SSESink) Error(code, message string) error {
	return s.W.Event("error", map[string]any{"code": code, "message": message})
}
