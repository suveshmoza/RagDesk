package query

import (
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

func TestCitationTrackerDiscardsFabricated(t *testing.T) {
	ok := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	bad := uuid.MustParse("99999999-9999-9999-9999-999999999999")
	hit := retrieval.ChunkHit{
		ChunkID: ok, DocumentID: uuid.New(),
		DocumentTitle: "Policy", HeadingPath: "Refunds", Content: "body",
	}
	tr := newCitationTracker([]uuid.UUID{ok}, []retrieval.ChunkHit{hit})

	fresh := tr.Update("fake [cite:" + bad.String() + "]")
	if len(fresh) != 0 {
		t.Fatalf("fabricated emitted: %+v", fresh)
	}
	if tr.Report().Correctness != 0 || len(tr.Report().Invalid) != 1 {
		t.Fatalf("report=%+v", tr.Report())
	}

	fresh = tr.Update("fake [cite:" + bad.String() + "] real [cite:" + ok.String() + "]")
	if len(fresh) != 1 || fresh[0].ChunkID != ok || fresh[0].Title != "Policy" {
		t.Fatalf("fresh=%+v", fresh)
	}
	fresh = tr.Update("real [cite:" + ok.String() + "]")
	if len(fresh) != 0 {
		t.Fatalf("duplicate emit: %+v", fresh)
	}
}

func TestCitationTrackerCorrectnessPartial(t *testing.T) {
	ok := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	bad := uuid.MustParse("99999999-9999-9999-9999-999999999999")
	hit := retrieval.ChunkHit{ChunkID: ok, DocumentID: uuid.New(), DocumentTitle: "T", Content: "c"}
	tr := newCitationTracker([]uuid.UUID{ok}, []retrieval.ChunkHit{hit})
	_ = tr.Update("a [cite:" + ok.String() + "] b [cite:" + bad.String() + "]")
	if tr.Report().Correctness != 0.5 {
		t.Fatalf("correctness=%v", tr.Report().Correctness)
	}
}

func TestCitationTrackerFeedMatchesUpdate(t *testing.T) {
	ok := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	hit := retrieval.ChunkHit{ChunkID: ok, DocumentID: uuid.New(), DocumentTitle: "T", Content: "c"}
	full := "prefix [cite:" + ok.String() + "] suffix"

	feed := newCitationTracker([]uuid.UUID{ok}, []retrieval.ChunkHit{hit})
	var got []uuid.UUID
	for _, part := range []string{"prefix ", "[cite:" + ok.String(), "] suffix"} {
		for _, src := range feed.Feed(part) {
			got = append(got, src.ChunkID)
		}
	}

	batch := newCitationTracker([]uuid.UUID{ok}, []retrieval.ChunkHit{hit})
	want := batch.Update(full)
	if len(got) != len(want) || (len(got) == 1 && got[0] != want[0].ChunkID) {
		t.Fatalf("feed=%v update=%+v", got, want)
	}
	if feed.Report().Correctness != batch.Report().Correctness {
		t.Fatalf("correctness feed=%v update=%v", feed.Report().Correctness, batch.Report().Correctness)
	}
}
