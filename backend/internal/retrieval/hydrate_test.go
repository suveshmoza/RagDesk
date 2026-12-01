package retrieval_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
)

func TestHydrateTrustedHappyPath(t *testing.T) {
	org := uuid.New()
	docID := uuid.New()
	chunkID := uuid.New()
	heading := "Billing > Refunds"
	db := &fakeDocStore{
		chunks: map[uuid.UUID]retrieval.ChunkRecord{
			chunkID: {
				ID: chunkID, OrgID: org, DocumentID: docID,
				Content: "Refund within 14 days.", HeadingPath: heading,
				ChunkIndex: 0, ChunkerVersion: "heading-v1",
			},
		},
		docs: map[uuid.UUID]retrieval.DocumentRecord{
			docID: {ID: docID, OrgID: org, Title: "Billing", Status: "ready", Version: 1},
		},
	}

	got, err := retrieval.HydrateTrusted(context.Background(), db, org, []retrieval.CandidateHit{{
		ChunkID: chunkID, DocumentID: docID, DocumentVersion: 1, VectorScore: 0.9,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d", len(got))
	}
	h := got[0]
	if h.DocumentTitle != "Billing" || h.HeadingPath != heading || h.Content != "Refund within 14 days." {
		t.Fatalf("hit=%+v", h)
	}
	if h.VectorScore != 0.9 || h.DocumentVersion != 1 {
		t.Fatalf("hit=%+v", h)
	}
}

func TestHydrateTrustedDropsMissingChunk(t *testing.T) {
	org := uuid.New()
	db := &fakeDocStore{chunks: map[uuid.UUID]retrieval.ChunkRecord{}, docs: map[uuid.UUID]retrieval.DocumentRecord{}}
	got, err := retrieval.HydrateTrusted(context.Background(), db, org, []retrieval.CandidateHit{{
		ChunkID: uuid.New(), VectorScore: 0.5,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestHydrateTrustedDropsNonReadyDocument(t *testing.T) {
	org := uuid.New()
	docID := uuid.New()
	chunkID := uuid.New()
	db := &fakeDocStore{
		chunks: map[uuid.UUID]retrieval.ChunkRecord{
			chunkID: {ID: chunkID, OrgID: org, DocumentID: docID, Content: "x"},
		},
		docs: map[uuid.UUID]retrieval.DocumentRecord{
			docID: {ID: docID, OrgID: org, Title: "T", Status: "deleting", Version: 1},
		},
	}
	got, err := retrieval.HydrateTrusted(context.Background(), db, org, []retrieval.CandidateHit{{
		ChunkID: chunkID, VectorScore: 0.8,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestHydrateTrustedDropsStaleVersion(t *testing.T) {
	org := uuid.New()
	docID := uuid.New()
	chunkID := uuid.New()
	db := &fakeDocStore{
		chunks: map[uuid.UUID]retrieval.ChunkRecord{
			chunkID: {ID: chunkID, OrgID: org, DocumentID: docID, Content: "x"},
		},
		docs: map[uuid.UUID]retrieval.DocumentRecord{
			docID: {ID: docID, OrgID: org, Title: "T", Status: "ready", Version: 3},
		},
	}
	got, err := retrieval.HydrateTrusted(context.Background(), db, org, []retrieval.CandidateHit{{
		ChunkID: chunkID, DocumentVersion: 1, VectorScore: 0.8,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestHydrateTrustedPostgresWinsOverVectorMetadata(t *testing.T) {
	org := uuid.New()
	docID := uuid.New()
	chunkID := uuid.New()
	heading := "From Postgres"
	db := &fakeDocStore{
		chunks: map[uuid.UUID]retrieval.ChunkRecord{
			chunkID: {
				ID: chunkID, OrgID: org, DocumentID: docID,
				Content: "trusted body", HeadingPath: heading, ChunkIndex: 2, ChunkerVersion: "heading-v1",
			},
		},
		docs: map[uuid.UUID]retrieval.DocumentRecord{
			docID: {ID: docID, OrgID: org, Title: "Trusted Title", Status: "ready", Version: 2},
		},
	}
	got, err := retrieval.HydrateTrusted(context.Background(), db, org, []retrieval.CandidateHit{{
		ChunkID: chunkID, DocumentID: uuid.New(), HeadingPath: "From Vector",
		DocumentVersion: 2, VectorScore: 0.4,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d", len(got))
	}
	if got[0].DocumentTitle != "Trusted Title" || got[0].HeadingPath != "From Postgres" || got[0].Content != "trusted body" {
		t.Fatalf("hit=%+v", got[0])
	}
	if got[0].ChunkIndex != 2 || got[0].DocumentVersion != 2 {
		t.Fatalf("hit=%+v", got[0])
	}
}

func TestHydrateTrustedRejectsNilOrg(t *testing.T) {
	_, err := retrieval.HydrateTrusted(context.Background(), &fakeDocStore{}, uuid.Nil, nil)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind=%v", providers.KindOf(err))
	}
}

func TestHydrateTrustedPreservesCandidateOrder(t *testing.T) {
	org := uuid.New()
	docID := uuid.New()
	c1, c2 := uuid.New(), uuid.New()
	db := &fakeDocStore{
		chunks: map[uuid.UUID]retrieval.ChunkRecord{
			c1: {ID: c1, OrgID: org, DocumentID: docID, Content: "one"},
			c2: {ID: c2, OrgID: org, DocumentID: docID, Content: "two"},
		},
		docs: map[uuid.UUID]retrieval.DocumentRecord{
			docID: {ID: docID, OrgID: org, Title: "T", Status: "ready", Version: 1},
		},
	}
	got, err := retrieval.HydrateTrusted(context.Background(), db, org, []retrieval.CandidateHit{
		{ChunkID: c2, VectorScore: 0.5},
		{ChunkID: c1, VectorScore: 0.9},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ChunkID != c2 || got[1].ChunkID != c1 {
		t.Fatalf("order=%+v", got)
	}
}

type fakeDocStore struct {
	chunks map[uuid.UUID]retrieval.ChunkRecord
	docs   map[uuid.UUID]retrieval.DocumentRecord
}

func (f *fakeDocStore) GetChunksByIDs(_ context.Context, orgID uuid.UUID, ids []uuid.UUID) ([]retrieval.ChunkRecord, error) {
	var out []retrieval.ChunkRecord
	for _, id := range ids {
		c, ok := f.chunks[id]
		if !ok || c.OrgID != orgID {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func (f *fakeDocStore) GetDocument(_ context.Context, orgID, id uuid.UUID) (retrieval.DocumentRecord, error) {
	d, ok := f.docs[id]
	if !ok || d.OrgID != orgID {
		return retrieval.DocumentRecord{}, store.ErrNotFound
	}
	return d, nil
}
