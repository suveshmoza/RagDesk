package retrieval

import (
	"testing"

	"github.com/google/uuid"
)

func TestApplyRerankDisabledPreservesOrder(t *testing.T) {
	a := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	b := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	hits := []ChunkHit{
		{ChunkID: b, Content: "unrelated", VectorScore: 0.5},
		{ChunkID: a, Content: "refund policy details", VectorScore: 0.9},
	}

	out := ApplyRerank(hits, "refund policy", false, 0.7)
	if len(out) != 2 {
		t.Fatalf("len=%d", len(out))
	}
	if out[0].ChunkID != b || out[1].ChunkID != a {
		t.Fatalf("order changed with hybrid off: %v then %v", out[0].ChunkID, out[1].ChunkID)
	}
	if out[0].RerankScore != nil || out[1].RerankScore != nil {
		t.Fatal("expected nil RerankScore when hybrid off")
	}
	if out[0].Rank != 1 || out[1].Rank != 2 {
		t.Fatalf("ranks=%d,%d", out[0].Rank, out[1].Rank)
	}
}

func TestApplyRerankHybridPromotesLexicalMatch(t *testing.T) {
	lowVec := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	highVec := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	hits := []ChunkHit{
		{ChunkID: highVec, Content: "completely unrelated text about weather", VectorScore: 0.95},
		{ChunkID: lowVec, Content: "how to request a refund under the policy", VectorScore: 0.40},
	}

	// Heavy lexical weight so overlap can beat vector score.
	out := ApplyRerank(hits, "request a refund under the policy", true, 0.3)
	if out[0].ChunkID != lowVec {
		t.Fatalf("expected lexical hit first, got %v (scores %v %v)",
			out[0].ChunkID, deref(out[0].RerankScore), deref(out[1].RerankScore))
	}
	if out[0].RerankScore == nil || out[1].RerankScore == nil {
		t.Fatal("expected RerankScore when hybrid on")
	}
	if out[0].Rank != 1 || out[1].Rank != 2 {
		t.Fatalf("ranks=%d,%d", out[0].Rank, out[1].Rank)
	}
}

func TestApplyRerankTieBreakByVectorThenUUID(t *testing.T) {
	// Same content → same lexical; different vector scores → higher vector wins.
	low := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	high := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	hits := []ChunkHit{
		{ChunkID: low, Content: "alpha beta", VectorScore: 0.5},
		{ChunkID: high, Content: "alpha beta", VectorScore: 0.8},
	}
	out := ApplyRerank(hits, "alpha beta", true, 0.5)
	if out[0].ChunkID != high {
		t.Fatalf("expected higher vector first, got %v", out[0].ChunkID)
	}

	// Equal vector + equal lexical → lower UUID string first.
	a := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	c := uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc")
	tied := []ChunkHit{
		{ChunkID: c, Content: "alpha beta", VectorScore: 0.7},
		{ChunkID: a, Content: "alpha beta", VectorScore: 0.7},
	}
	out = ApplyRerank(tied, "alpha beta", true, 0.5)
	if out[0].ChunkID != a {
		t.Fatalf("expected lower UUID first on full tie, got %v", out[0].ChunkID)
	}
}

func TestApplyRerankDeterministic(t *testing.T) {
	hits := []ChunkHit{
		{ChunkID: uuid.MustParse("33333333-3333-3333-3333-333333333333"), Content: "cats and dogs", VectorScore: 0.6},
		{ChunkID: uuid.MustParse("11111111-1111-1111-1111-111111111111"), Content: "refund policy", VectorScore: 0.55},
		{ChunkID: uuid.MustParse("22222222-2222-2222-2222-222222222222"), Content: "shipping times", VectorScore: 0.7},
	}
	a := ApplyRerank(hits, "refund policy shipping", true, 0.7)
	b := ApplyRerank(hits, "refund policy shipping", true, 0.7)
	if len(a) != len(b) {
		t.Fatal("length mismatch")
	}
	for i := range a {
		if a[i].ChunkID != b[i].ChunkID || a[i].Rank != b[i].Rank {
			t.Fatalf("non-deterministic at %d: %v vs %v", i, a[i].ChunkID, b[i].ChunkID)
		}
		if deref(a[i].RerankScore) != deref(b[i].RerankScore) {
			t.Fatalf("score drift at %d", i)
		}
	}
}

func TestApplyRerankEmpty(t *testing.T) {
	if out := ApplyRerank(nil, "q", true, 0.7); out != nil {
		t.Fatalf("want nil, got %#v", out)
	}
}

func TestApplyRerankHeadingBoost(t *testing.T) {
	plain := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	headed := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	hits := []ChunkHit{
		{ChunkID: plain, Content: "general notes", HeadingPath: "", VectorScore: 0.5},
		{ChunkID: headed, Content: "general notes", HeadingPath: "Refund Policy", VectorScore: 0.5},
	}
	out := ApplyRerank(hits, "refund policy", true, 0.5)
	if out[0].ChunkID != headed {
		t.Fatalf("expected heading overlap boost to win, got %v (scores %v %v)",
			out[0].ChunkID, deref(out[0].RerankScore), deref(out[1].RerankScore))
	}
}

func TestLexicalScoreOverlap(t *testing.T) {
	q := tokenSet("Refund Policy!")
	got := lexicalScore(q, "See our refund policy page.", "")
	if got <= 0 || got > 1 {
		t.Fatalf("lexical=%v", got)
	}
	// Both "refund" and "policy" overlap → 1.0 content overlap.
	if got != 1.0 {
		t.Fatalf("want 1.0 content overlap, got %v", got)
	}
}

func deref(p *float64) float64 {
	if p == nil {
		return -1
	}
	return *p
}
