package eval_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/eval"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

func TestAbstentionCorrect(t *testing.T) {
	match := eval.AbstentionCorrect(true, true, false)
	if match == nil || !*match {
		t.Fatalf("match %v", match)
	}
	miss := eval.AbstentionCorrect(true, false, false)
	if miss == nil || *miss {
		t.Fatalf("miss %v", miss)
	}
	if eval.AbstentionCorrect(false, false, true) != nil {
		t.Fatal("failure counted as abstention")
	}
}

func TestCitationValidity(t *testing.T) {
	allowed := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	other := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")

	if eval.CitationValidity(generation.CitationReport{}) != nil {
		t.Fatal("no markers should be unset")
	}

	valid := generation.ValidateCitations("see [cite:"+allowed.String()+"]", []uuid.UUID{allowed}, nil)
	got := eval.CitationValidity(valid)
	if got == nil || *got != 1 {
		t.Fatalf("valid %v", got)
	}

	invalid := generation.ValidateCitations("see [cite:"+other.String()+"]", []uuid.UUID{allowed}, nil)
	got = eval.CitationValidity(invalid)
	if got == nil || *got != 0 {
		t.Fatalf("invalid %v", got)
	}

	malformed := generation.ValidateCitations("see [cite:not-a-uuid]", nil, nil)
	got = eval.CitationValidity(malformed)
	if got == nil || *got != 0 {
		t.Fatalf("malformed %v", got)
	}

	mixed := generation.ValidateCitations("ok [cite:"+allowed.String()+"] bad [cite:nope]", []uuid.UUID{allowed}, nil)
	got = eval.CitationValidity(mixed)
	if got == nil || *got != 0 {
		t.Fatalf("mixed %v", got)
	}
}

func TestLatencyAndCost(t *testing.T) {
	if eval.LatencyMs(1500*time.Microsecond) != 1 || eval.LatencyMs(2*time.Millisecond) != 2 || eval.LatencyMs(-time.Second) != 0 {
		t.Fatal("latency")
	}

	prompt, completion := eval.UsageTokens(llm.Usage{PromptTokens: 1_000_000, CompletionTokens: 500_000})
	if prompt != 1_000_000 || completion != 500_000 {
		t.Fatalf("tokens %d %d", prompt, completion)
	}
	if p, c := eval.UsageTokens(llm.Usage{PromptTokens: -3, CompletionTokens: 4}); p != 0 || c != 4 {
		t.Fatalf("clamped %d %d", p, c)
	}

	cost := eval.EstimatedCostUSD(1_000_000, 500_000, 2, 4)
	if cost != 4 {
		t.Fatalf("cost %v", cost)
	}
	if eval.EstimatedCostUSD(1_000_000, 500_000, 0, 0) != 0 {
		t.Fatal("zero rates")
	}
}

func TestClassifyFailure(t *testing.T) {
	if f := eval.ClassifyFailure(nil); f.Failed || f.Kind != nil {
		t.Fatalf("nil %+v", f)
	}
	assertKind(t, context.DeadlineExceeded, eval.FailureTimeout)
	assertKind(t, providers.NewError(providers.KindUnavailable, "down"), eval.FailureUnavailable)
	assertKind(t, providers.NewError(providers.KindAuth, "no"), eval.FailureError)
	assertKind(t, errors.New("boom"), eval.FailureError)
	assertKind(t, context.Canceled, eval.FailureError)
}

func assertKind(t *testing.T, err error, want string) {
	t.Helper()
	got := eval.ClassifyFailure(err)
	if !got.Failed || got.Kind == nil || *got.Kind != want {
		t.Fatalf("got %+v want %s", got, want)
	}
}
