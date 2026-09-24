package dashboard_test

import (
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/dashboard"
)

func TestQuestionFingerprintStableAndNormalized(t *testing.T) {
	a := dashboard.QuestionFingerprint("  How do I reset my password?! ")
	b := dashboard.QuestionFingerprint("how do i reset my password")
	if a == "" || a != b {
		t.Fatalf("fingerprint mismatch: %q vs %q", a, b)
	}
	c := dashboard.QuestionFingerprint("something else")
	if a == c {
		t.Fatal("different questions must not collide")
	}
}

func TestRateWithMinSample(t *testing.T) {
	rate, ok := dashboard.RateWithMinSample(8, 9, 10)
	if ok || rate != nil {
		t.Fatalf("expected insufficient sample, got rate=%v ok=%v", rate, ok)
	}
	rate, ok = dashboard.RateWithMinSample(8, 10, 10)
	if !ok || rate == nil || *rate != 0.8 {
		t.Fatalf("got rate=%v ok=%v", rate, ok)
	}
}

func TestEstimateCostUSD(t *testing.T) {
	got := dashboard.EstimateCostUSD(1_000_000, 500_000, 1.0, 2.0)
	want := 1.0 + 1.0
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
}
