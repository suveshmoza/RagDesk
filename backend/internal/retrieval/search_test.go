package retrieval_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector/memory"
)

func TestSearchVectorsOrgScoped(t *testing.T) {
	store, err := memory.New(4)
	if err != nil {
		t.Fatal(err)
	}
	orgA := uuid.New()
	orgB := uuid.New()
	chunkA := uuid.New()
	chunkB := uuid.New()

	vecA := []float32{1, 0, 0, 0}
	vecB := []float32{0, 1, 0, 0}
	if err := store.Upsert(context.Background(), []vector.Record{
		{
			ID:     chunkA,
			Vector: vecA,
			Metadata: vector.Metadata{
				ChunkID: chunkA, OrgID: orgA, DocumentID: uuid.New(), HeadingPath: "A",
			},
		},
		{
			ID:     chunkB,
			Vector: vecB,
			Metadata: vector.Metadata{
				ChunkID: chunkB, OrgID: orgB, DocumentID: uuid.New(), HeadingPath: "B",
			},
		},
	}); err != nil {
		t.Fatal(err)
	}

	hits, err := retrieval.SearchVectors(context.Background(), store, orgA, vecA, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].ChunkID != chunkA {
		t.Fatalf("hits=%+v", hits)
	}
	if hits[0].VectorScore <= 0 {
		t.Fatalf("score=%v", hits[0].VectorScore)
	}

	cross, err := retrieval.SearchVectors(context.Background(), store, orgB, vecA, 8)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range cross {
		if h.ChunkID == chunkA {
			t.Fatalf("org B saw org A chunk: %+v", h)
		}
	}
}

func TestSearchVectorsEmptyOK(t *testing.T) {
	store, err := memory.New(4)
	if err != nil {
		t.Fatal(err)
	}
	hits, err := retrieval.SearchVectors(context.Background(), store, uuid.New(), []float32{1, 0, 0, 0}, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("want empty, got %+v", hits)
	}
}

func TestSearchVectorsRejectsNilOrg(t *testing.T) {
	store, err := memory.New(4)
	if err != nil {
		t.Fatal(err)
	}
	_, err = retrieval.SearchVectors(context.Background(), store, uuid.Nil, []float32{1, 0, 0, 0}, 8)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
	}
}

func TestSearchVectorsRejectsBadTopK(t *testing.T) {
	store, err := memory.New(4)
	if err != nil {
		t.Fatal(err)
	}
	_, err = retrieval.SearchVectors(context.Background(), store, uuid.New(), []float32{1, 0, 0, 0}, 0)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
	}
}
