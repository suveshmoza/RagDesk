//go:build integration

package integration

import (
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestHydrateTrustedIntegration(t *testing.T) {
	s := openStore(t)
	org, _ := seedOrgAdmin(t, s, "hyd-"+uuid.NewString()[:8])
	orgB, _ := seedOrgAdmin(t, s, "hyd-b-"+uuid.NewString()[:8])

	ready := mustCreateDocStatus(t, s, org.ID, "ready-doc", "ready body", "ready")
	deleting := mustCreateDocStatus(t, s, org.ID, "del-doc", "del body", "deleting")
	chunkReady := mustInsertChunkFull(t, s, org.ID, ready.ID, "Ready > Path", "trusted ready content", 0)
	chunkDel := mustInsertChunkFull(t, s, org.ID, deleting.ID, "", "should drop", 0)
	chunkOther := mustInsertChunkFull(t, s, orgB.ID, mustCreateDocStatus(t, s, orgB.ID, "other", "x", "ready").ID, "", "other org", 0)

	got, err := retrieval.HydrateTrusted(ctx(t), retrieval.AdaptStore(s), org.ID, []retrieval.CandidateHit{
		{ChunkID: chunkReady, DocumentVersion: int(ready.Version), VectorScore: 0.99},
		{ChunkID: chunkDel, VectorScore: 0.8},
		{ChunkID: chunkOther, VectorScore: 0.7},
		{ChunkID: uuid.New(), VectorScore: 0.6},                      // orphan
		{ChunkID: chunkReady, DocumentVersion: 99, VectorScore: 0.5}, // stale version
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 hit, got %+v", got)
	}
	if got[0].ChunkID != chunkReady || got[0].Content != "trusted ready content" {
		t.Fatalf("hit=%+v", got[0])
	}
	if got[0].DocumentTitle != "ready-doc" || got[0].HeadingPath != "Ready > Path" {
		t.Fatalf("hit=%+v", got[0])
	}
}

func TestPersistRetrievalsIntegration(t *testing.T) {
	s := openStore(t)
	org, user := seedOrgAdmin(t, s, "pers-"+uuid.NewString()[:8])
	doc := mustCreateDocStatus(t, s, org.ID, "persist-doc", "body", "ready")
	c1 := mustInsertChunkFull(t, s, org.ID, doc.ID, "", "chunk one", 0)
	c2 := mustInsertChunkFull(t, s, org.ID, doc.ID, "", "chunk two", 1)

	q, err := s.CreateQuery(ctx(t), postgres.CreateQueryParams{
		OrgID:         org.ID,
		UserID:        user.ID,
		Origin:        "live",
		Question:      "n/a",
		Status:        "streaming",
		LlmProvider:   "n/a",
		LlmModel:      "n/a",
		PromptVersion: "retrieval-only",
	})
	if err != nil {
		t.Fatalf("CreateQuery: %v", err)
	}

	score := 0.7
	hits := []retrieval.ChunkHit{
		{ChunkID: c1, Rank: 1, VectorScore: 0.9, RerankScore: &score, Selected: true},
		{ChunkID: c2, Rank: 2, VectorScore: 0.5, Selected: false},
	}
	if err := retrieval.PersistRetrievals(ctx(t), retrieval.AdaptStore(s), org.ID, &q.ID, hits); err != nil {
		t.Fatal(err)
	}
	rows, err := s.ListQueryRetrievalsByQuery(ctx(t), q.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows=%+v", rows)
	}
	if rows[0].ChunkID.Bytes != c1 || !rows[0].SelectedForContext || rows[0].Rank != 1 {
		t.Fatalf("row0=%+v", rows[0])
	}
	if rows[1].ChunkID.Bytes != c2 || rows[1].SelectedForContext {
		t.Fatalf("row1=%+v", rows[1])
	}

	// Second persist replaces the set (idempotent).
	if err := retrieval.PersistRetrievals(ctx(t), retrieval.AdaptStore(s), org.ID, &q.ID, []retrieval.ChunkHit{
		{ChunkID: c2, Rank: 1, VectorScore: 0.99, Selected: true},
	}); err != nil {
		t.Fatal(err)
	}
	rows, err = s.ListQueryRetrievalsByQuery(ctx(t), q.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].ChunkID.Bytes != c2 || rows[0].Rank != 1 || !rows[0].SelectedForContext {
		t.Fatalf("after replace=%+v", rows)
	}

	// Cross-org query id must fail.
	orgB, _ := seedOrgAdmin(t, s, "pers-b-"+uuid.NewString()[:8])
	err = retrieval.PersistRetrievals(ctx(t), retrieval.AdaptStore(s), orgB.ID, &q.ID, hits)
	if err == nil {
		t.Fatal("expected cross-org persist to fail")
	}
}

func mustCreateDocStatus(t *testing.T, s *postgres.Store, orgID uuid.UUID, title, body, status string) postgres.Document {
	t.Helper()
	doc, err := s.CreateDocument(ctx(t), postgres.CreateDocumentParams{
		OrgID:       orgID,
		SourceType:  "upload",
		Title:       title,
		RawContent:  body,
		ContentHash: "hash-" + uuid.NewString(),
		Status:      status,
		Version:     1,
	})
	if err != nil {
		t.Fatalf("CreateDocument: %v", err)
	}
	return doc
}

func mustInsertChunkFull(t *testing.T, s *postgres.Store, orgID, docID uuid.UUID, heading, content string, index int32) uuid.UUID {
	t.Helper()
	id := uuid.New()
	var headingPtr *string
	if heading != "" {
		headingPtr = &heading
	}
	err := s.InsertChunks(ctx(t), []postgres.InsertChunksParams{{
		ID:                id,
		OrgID:             orgID,
		DocumentID:        docID,
		VectorID:          "vec-" + id.String(),
		Content:           content,
		ContentHash:       "chash-" + id.String(),
		TokenCount:        3,
		HeadingPath:       headingPtr,
		ChunkIndex:        index,
		ChunkerVersion:    "heading-v1",
		EmbeddingProvider: "fake",
		EmbeddingModel:    "fake",
	}})
	if err != nil {
		t.Fatalf("InsertChunks: %v", err)
	}
	return id
}
