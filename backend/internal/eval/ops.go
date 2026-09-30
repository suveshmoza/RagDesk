package eval

import (
	"math"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/dashboard"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

const (
	FailureTimeout     = "timeout"
	FailureUnavailable = "unavailable"
	FailureError       = "error"
	FailureJudgeParse  = "judge_parse"
)

// AbstentionCorrect is true when the case's expect_abstain matches Decision.Abstained.
// A provider failure leaves it unset so the case is not scored as an abstention.
func AbstentionCorrect(expectAbstain, abstained, failed bool) *bool {
	if failed {
		return nil
	}
	ok := expectAbstain == abstained
	return &ok
}

// CitationValidity is 1 when every parsed cite is in the allow-list and none are malformed.
// It is 0 when the citation report has invalid or malformed markers.
// It is nil when the answer has no cite markers. Citation correctness stays on CitationCorrectness.
func CitationValidity(report generation.CitationReport) *float64 {
	if len(report.Parsed) == 0 && report.Malformed == 0 {
		return nil
	}
	score := 0.0
	if len(report.Invalid) == 0 && report.Malformed == 0 {
		score = 1
	}
	return &score
}

// LatencyMs converts a case timer to the eval_results.latency_ms column.
// Sub-millisecond durations truncate toward zero. Negative durations are 0.
func LatencyMs(d time.Duration) int32 {
	if d <= 0 {
		return 0
	}
	ms := d.Milliseconds()
	if ms > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(ms)
}

// UsageTokens clamps llm.Usage into the eval_results token columns.
func UsageTokens(usage llm.Usage) (prompt, completion int32) {
	return clampToken(usage.PromptTokens), clampToken(usage.CompletionTokens)
}

// EstimatedCostUSD applies DASHBOARD_COST_*_USD_PER_1M. Zero rates price local models at zero.
func EstimatedCostUSD(promptTokens, completionTokens int, promptUSDPer1M, completionUSDPer1M float64) float64 {
	return dashboard.EstimateCostUSD(int64(promptTokens), int64(completionTokens), promptUSDPer1M, completionUSDPer1M)
}

// CaseFailure is the eval_results failed flag and bounded failure_kind.
// Kind is nil when the case did not fail.
type CaseFailure struct {
	Failed bool
	Kind   *string
}

// ClassifyFailure maps a provider error onto timeout, unavailable, or error.
// A nil error is not a failure. Other kinds, including cancellation, are error.
func ClassifyFailure(err error) CaseFailure {
	if err == nil {
		return CaseFailure{}
	}
	kind := FailureError
	switch providers.KindOf(err) {
	case providers.KindTimeout:
		kind = FailureTimeout
	case providers.KindUnavailable:
		kind = FailureUnavailable
	}
	return CaseFailure{Failed: true, Kind: &kind}
}

func clampToken(n int) int32 {
	if n < 0 {
		return 0
	}
	if n > math.MaxInt32 {
		return math.MaxInt32
	}
	return int32(n)
}
