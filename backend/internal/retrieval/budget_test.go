package retrieval

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
)

func TestSelectContextMaxChunks(t *testing.T) {
	hits := rankedHits(
		"one two three",
		"four five six",
		"seven eight nine",
	)
	out := SelectContext(hits, 2, 3000, 0)
	sel := SelectedHits(out)
	if len(sel) != 2 {
		t.Fatalf("selected=%d want 2", len(sel))
	}
	if !out[0].Selected || !out[1].Selected || out[2].Selected {
		t.Fatalf("flags=%v,%v,%v", out[0].Selected, out[1].Selected, out[2].Selected)
	}
	if len(out) != 3 {
		t.Fatalf("hits len=%d (all candidates must remain)", len(out))
	}
}

func TestSelectContextTokenBudget(t *testing.T) {
	// Each phrase is a few tokens; budget allows only the first two.
	a := "alpha beta gamma"
	b := "delta epsilon zeta"
	c := "eta theta iota"
	hits := rankedHits(a, b, c)
	budget := ingestion.CountTokens(a) + ingestion.CountTokens(b)
	out := SelectContext(hits, 6, budget, 0)
	sel := SelectedHits(out)
	if len(sel) != 2 {
		t.Fatalf("selected=%d want 2 (budget=%d)", len(sel), budget)
	}
	if out[2].Selected {
		t.Fatal("third hit should not be selected")
	}
}

func TestSelectContextFirstChunkOversized(t *testing.T) {
	huge := strings.Repeat("word ", 100) // well over a tiny budget
	hits := rankedHits(huge, "tiny")
	budget := 5
	if ingestion.CountTokens(huge) <= budget {
		t.Fatal("test setup: huge should exceed budget")
	}
	out := SelectContext(hits, 6, budget, 0)
	sel := SelectedHits(out)
	if len(sel) != 1 {
		t.Fatalf("selected=%d want 1 (first oversized allowed)", len(sel))
	}
	if !out[0].Selected || out[1].Selected {
		t.Fatalf("flags=%v,%v", out[0].Selected, out[1].Selected)
	}
}

func TestSelectContextMinVectorScore(t *testing.T) {
	hits := []ChunkHit{
		{ChunkID: uuid.MustParse("11111111-1111-1111-1111-111111111111"), Content: "alpha", VectorScore: 0.2, Rank: 1},
		{ChunkID: uuid.MustParse("22222222-2222-2222-2222-222222222222"), Content: "beta", VectorScore: 0.9, Rank: 2},
		{ChunkID: uuid.MustParse("33333333-3333-3333-3333-333333333333"), Content: "gamma", VectorScore: 0.1, Rank: 3},
	}
	out := SelectContext(hits, 6, 3000, 0.5)
	sel := SelectedHits(out)
	if len(sel) != 1 || sel[0].ChunkID != hits[1].ChunkID {
		t.Fatalf("selected=%v want only high-score hit", sel)
	}
	if len(out) != 3 {
		t.Fatalf("all hits should remain, got %d", len(out))
	}
}

func TestSelectContextMinScoreMaySelectNone(t *testing.T) {
	hits := rankedHits("alpha", "beta")
	for i := range hits {
		hits[i].VectorScore = 0.1
	}
	out := SelectContext(hits, 6, 3000, 0.5)
	if len(SelectedHits(out)) != 0 {
		t.Fatal("expected empty selection when all below min score")
	}
}

func TestSelectContextEmpty(t *testing.T) {
	if out := SelectContext(nil, 6, 3000, 0); out != nil {
		t.Fatalf("want nil, got %#v", out)
	}
}

func TestSelectContextDoesNotMutateInput(t *testing.T) {
	hits := rankedHits("one two")
	_ = SelectContext(hits, 6, 3000, 0)
	if hits[0].Selected {
		t.Fatal("input should not be mutated")
	}
}

func rankedHits(contents ...string) []ChunkHit {
	ids := []string{
		"11111111-1111-1111-1111-111111111111",
		"22222222-2222-2222-2222-222222222222",
		"33333333-3333-3333-3333-333333333333",
		"44444444-4444-4444-4444-444444444444",
	}
	out := make([]ChunkHit, len(contents))
	for i, c := range contents {
		out[i] = ChunkHit{
			ChunkID:     uuid.MustParse(ids[i]),
			Content:     c,
			VectorScore: 1.0 - float64(i)*0.01,
			Rank:        i + 1,
		}
	}
	return out
}
