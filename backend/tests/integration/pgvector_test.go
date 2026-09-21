//go:build integration

package integration

import (
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
	vecpg "github.com/suveshmoza/ragdesk/backend/internal/store/vector/pgvector"
)

func TestPGVectorStoreOrgIsolation(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	pool := openVectorPool(t)

	orgA, _ := seedOrgAdmin(t, s, "vec-a-"+uuid.NewString()[:8])
	orgB, _ := seedOrgAdmin(t, s, "vec-b-"+uuid.NewString()[:8])

	docA := mustCreateDoc(t, s, orgA.ID, "Doc A")
	docB := mustCreateDoc(t, s, orgB.ID, "Doc B")
	chunkA := mustInsertChunk(t, s, orgA.ID, docA.ID, "heading/a")
	chunkB := mustInsertChunk(t, s, orgB.ID, docB.ID, "heading/b")

	store, err := vecpg.New(pool, vecpg.Options{Dimensions: 768, EmbeddingModel: "nomic-embed-text"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	vecA := unitVector(768, 0)
	vecB := unitVector(768, 1)
	err = store.Upsert(c, []vector.Record{
		{
			ID:     chunkA,
			Vector: vecA,
			Metadata: vector.Metadata{
				ChunkID:        chunkA,
				OrgID:          orgA.ID,
				DocumentID:     docA.ID,
				HeadingPath:    "heading/a",
				EmbeddingModel: "nomic-embed-text",
			},
		},
		{
			ID:     chunkB,
			Vector: vecB,
			Metadata: vector.Metadata{
				ChunkID:        chunkB,
				OrgID:          orgB.ID,
				DocumentID:     docB.ID,
				EmbeddingModel: "nomic-embed-text",
			},
		},
	})
	if err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	hitsA, err := store.Query(c, vector.QueryRequest{OrgID: orgA.ID, Vector: vecA, TopK: 5})
	if err != nil {
		t.Fatalf("Query A: %v", err)
	}
	if len(hitsA) != 1 || hitsA[0].ID != chunkA {
		t.Fatalf("hitsA = %#v", hitsA)
	}
	if hitsA[0].Metadata.DocumentID != docA.ID || hitsA[0].Metadata.HeadingPath != "heading/a" {
		t.Fatalf("metadata A = %#v", hitsA[0].Metadata)
	}
	if hitsA[0].Score <= 0 {
		t.Fatalf("score A = %v", hitsA[0].Score)
	}

	hitsCross, err := store.Query(c, vector.QueryRequest{OrgID: orgB.ID, Vector: vecA, TopK: 5})
	if err != nil {
		t.Fatalf("Query cross: %v", err)
	}
	for _, h := range hitsCross {
		if h.ID == chunkA {
			t.Fatalf("org B query returned org A chunk: %#v", hitsCross)
		}
	}

	if err := store.Delete(c, orgA.ID, []uuid.UUID{chunkA}); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	hitsAfter, err := store.Query(c, vector.QueryRequest{OrgID: orgA.ID, Vector: vecA, TopK: 5})
	if err != nil {
		t.Fatalf("Query after delete: %v", err)
	}
	if len(hitsAfter) != 0 {
		t.Fatalf("expected empty after delete, got %#v", hitsAfter)
	}
}

func TestPGVectorDimMismatch(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	pool := openVectorPool(t)

	org, _ := seedOrgAdmin(t, s, "vec-dim-"+uuid.NewString()[:8])
	doc := mustCreateDoc(t, s, org.ID, "Dim")
	chunkID := mustInsertChunk(t, s, org.ID, doc.ID, "")

	store, err := vecpg.New(pool, vecpg.Options{Dimensions: 768, EmbeddingModel: "nomic-embed-text"})
	if err != nil {
		t.Fatal(err)
	}
	err = store.Upsert(c, []vector.Record{{
		ID:     chunkID,
		Vector: make([]float32, 3),
		Metadata: vector.Metadata{
			ChunkID: chunkID,
			OrgID:   org.ID,
		},
	}})
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
	}
}

func TestPGVectorHealth(t *testing.T) {
	_ = openStore(t) // migrations
	pool := openVectorPool(t)
	store, err := vecpg.New(pool, vecpg.Options{Dimensions: 768, EmbeddingModel: "nomic-embed-text"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Health(ctx(t)); err != nil {
		t.Fatalf("Health: %v", err)
	}
	if store.Provider() != "pgvector" {
		t.Fatalf("Provider = %s", store.Provider())
	}
}

func mustCreateDoc(t *testing.T, s *postgres.Store, orgID uuid.UUID, title string) postgres.Document {
	t.Helper()
	doc, err := s.CreateDocument(ctx(t), postgres.CreateDocumentParams{
		OrgID:       orgID,
		SourceType:  "upload",
		Title:       title,
		RawContent:  "content",
		ContentHash: "hash-" + uuid.NewString(),
		Status:      "ready",
		Version:     1,
	})
	if err != nil {
		t.Fatalf("CreateDocument: %v", err)
	}
	return doc
}

func mustInsertChunk(t *testing.T, s *postgres.Store, orgID, docID uuid.UUID, heading string) uuid.UUID {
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
		Content:           "chunk body",
		ContentHash:       "chash-" + id.String(),
		TokenCount:        3,
		HeadingPath:       headingPtr,
		ChunkIndex:        0,
		ChunkerVersion:    "v1",
		EmbeddingProvider: "ollama",
		EmbeddingModel:    "nomic-embed-text",
	}})
	if err != nil {
		t.Fatalf("InsertChunks: %v", err)
	}
	return id
}

func openVectorPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	pool, err := postgres.OpenPool(ctx(t), dsn)
	if err != nil {
		t.Fatalf("OpenPool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func unitVector(dim, hot int) []float32 {
	v := make([]float32, dim)
	v[hot%dim] = 1
	return v
}
