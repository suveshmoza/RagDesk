package generation_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

func TestValidateCitationsHappyPath(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	hit := retrieval.ChunkHit{
		ChunkID: id, DocumentID: uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		DocumentTitle: "Policy", HeadingPath: "Refunds", Content: "Fourteen days.",
	}
	answer := "Returns ok [cite:" + id.String() + "]."
	rep := generation.ValidateCitations(answer, []uuid.UUID{id}, []retrieval.ChunkHit{hit})
	if len(rep.Valid) != 1 || len(rep.Invalid) != 0 || rep.Malformed != 0 {
		t.Fatalf("report=%+v", rep)
	}
	if rep.Correctness != 1 {
		t.Fatalf("correctness=%v", rep.Correctness)
	}
	if len(rep.Sources) != 1 || rep.Sources[0].Title != "Policy" || rep.Sources[0].Snippet != "Fourteen days." {
		t.Fatalf("sources=%+v", rep.Sources)
	}
}

func TestValidateCitationsDiscardsFabricated(t *testing.T) {
	allowed := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	fake := uuid.MustParse("99999999-9999-9999-9999-999999999999")
	hit := retrieval.ChunkHit{
		ChunkID: allowed, DocumentID: uuid.New(),
		DocumentTitle: "Real", Content: "trusted body",
	}
	answer := "See [cite:" + fake.String() + "] and [cite:" + allowed.String() + "]."
	rep := generation.ValidateCitations(answer, []uuid.UUID{allowed}, []retrieval.ChunkHit{hit})
	if len(rep.Parsed) != 2 || len(rep.Valid) != 1 || len(rep.Invalid) != 1 {
		t.Fatalf("report=%+v", rep)
	}
	if rep.Invalid[0] != fake || rep.Valid[0] != allowed {
		t.Fatalf("report=%+v", rep)
	}
	if rep.Correctness != 0.5 {
		t.Fatalf("correctness=%v", rep.Correctness)
	}
	if len(rep.Sources) != 1 || rep.Sources[0].ChunkID != allowed {
		t.Fatalf("sources must only expose allowed: %+v", rep.Sources)
	}
	// Fabricated ID must never produce a source even if somehow in selected map.
}

func TestValidateCitationsIgnoresModelTitles(t *testing.T) {
	id := uuid.New()
	hit := retrieval.ChunkHit{
		ChunkID: id, DocumentID: uuid.New(),
		DocumentTitle: "DB Title", HeadingPath: "DB > Path",
		Content: strings.Repeat("x", 10),
	}
	// Model invents a title in prose; source card still uses DB fields.
	answer := `According to "Evil Title" [cite:` + id.String() + `]`
	rep := generation.ValidateCitations(answer, []uuid.UUID{id}, []retrieval.ChunkHit{hit})
	if len(rep.Sources) != 1 || rep.Sources[0].Title != "DB Title" || rep.Sources[0].HeadingPath != "DB > Path" {
		t.Fatalf("sources=%+v", rep.Sources)
	}
}

func TestValidateCitationsMalformed(t *testing.T) {
	rep := generation.ValidateCitations("See [cite:not-a-uuid] and [cite:].", nil, nil)
	if rep.Malformed != 2 || len(rep.Parsed) != 0 || rep.Correctness != 0 {
		t.Fatalf("report=%+v", rep)
	}
	rep = generation.ValidateCitations("no cites", nil, nil)
	if rep.Correctness != 1 || rep.Malformed != 0 {
		t.Fatalf("vacuous=%+v", rep)
	}
}

func TestCitationCorrectnessFormula(t *testing.T) {
	if generation.CitationCorrectness(2, 4, 0) != 0.5 {
		t.Fatal("expected 0.5")
	}
	if generation.CitationCorrectness(0, 0, 0) != 1 {
		t.Fatal("vacuous")
	}
	if generation.CitationCorrectness(0, 0, 1) != 0 {
		t.Fatal("malformed only")
	}
}

func TestSnippetRunes(t *testing.T) {
	got := generation.SnippetRunes("  hello world  ", 5)
	if got != "hello…" {
		t.Fatalf("got %q", got)
	}
}
