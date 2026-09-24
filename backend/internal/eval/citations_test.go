package eval_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/eval"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

func TestCitationCorrectnessForEvalOutput(t *testing.T) {
	ok := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	bad := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	hit := retrieval.ChunkHit{ChunkID: ok, DocumentID: uuid.New(), DocumentTitle: "T", Content: "body"}

	score := eval.CitationCorrectness(
		"claim [cite:"+ok.String()+"] fake [cite:"+bad.String()+"]",
		[]uuid.UUID{ok},
		[]retrieval.ChunkHit{hit},
	)
	if score != 0.5 {
		t.Fatalf("score=%v", score)
	}

	rep := eval.ValidateCitations(
		"only fake [cite:"+bad.String()+"]",
		[]uuid.UUID{ok},
		[]retrieval.ChunkHit{hit},
	)
	if rep.Correctness != 0 || len(rep.Sources) != 0 || len(rep.Invalid) != 1 {
		t.Fatalf("rep=%+v", rep)
	}
}
