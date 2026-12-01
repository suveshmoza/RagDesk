//go:build integration

package integration

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding/fake"
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector/memory"
)

func TestPipelineProcessIndexReady(t *testing.T) {
	s := openStore(t)
	org, _ := seedOrgAdmin(t, s, "pipe-"+uuid.NewString()[:8])
	doc := mustCreatePendingDoc(t, s, org.ID, "# Hello\n\nWorld content for indexing.\n")

	pipe := newTestPipeline(t, s, nil)
	job := &jobs.Job{ID: uuid.New(), OrgID: org.ID, DocumentID: doc.ID, Operation: jobs.OperationIndex}
	if err := pipe.ProcessIndex(ctx(t), job, "test-worker"); err != nil {
		t.Fatalf("ProcessIndex: %v", err)
	}

	got, err := s.GetDocument(ctx(t), org.ID, doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "ready" {
		t.Fatalf("status=%q", got.Status)
	}
	chunks, err := s.ListChunksByDocument(ctx(t), org.ID, doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) == 0 {
		t.Fatal("expected chunks")
	}
	for _, c := range chunks {
		if !c.IndexedAt.Valid {
			t.Fatalf("chunk %s missing indexed_at", c.ID)
		}
	}
}

func TestPipelineFaultInjectionRerun(t *testing.T) {
	stages := []string{
		ingestion.StageNormalize,
		ingestion.StageStageChunks,
		ingestion.StageEmbed,
		ingestion.StageUpsert,
		ingestion.StageFinalize,
	}
	for _, killAfter := range stages {
		t.Run(killAfter, func(t *testing.T) {
			s := openStore(t)
			org, _ := seedOrgAdmin(t, s, "fault-"+uuid.NewString()[:8])
			doc := mustCreatePendingDoc(t, s, org.ID, "# Billing\n\nRefund policy text here.\n")
			vec, err := memory.New(64)
			if err != nil {
				t.Fatal(err)
			}
			emb, err := fake.New(fake.Options{Dimensions: 64, MaxBatch: 8})
			if err != nil {
				t.Fatal(err)
			}

			var fired atomic.Bool
			pipe, err := ingestion.NewPipeline(ingestion.Config{
				DB:     ingestion.AdaptStore(s),
				Jobs:   s.Jobs(),
				Embed:  emb,
				Vector: vec,
				Chunk:  ingestion.DefaultChunkConfig(),
				AfterStage: func(stage string) error {
					if stage == killAfter && fired.CompareAndSwap(false, true) {
						return providers.Unavailable(errors.New("injected kill"))
					}
					return nil
				},
			})
			if err != nil {
				t.Fatal(err)
			}

			job := &jobs.Job{ID: uuid.New(), OrgID: org.ID, DocumentID: doc.ID, Operation: jobs.OperationIndex}
			err = pipe.ProcessIndex(ctx(t), job, "test-worker")
			if err == nil {
				t.Fatal("expected injected error")
			}
			if ingestion.IsPermanent(err) {
				t.Fatalf("injected error should be retryable, got permanent: %v", err)
			}

			// Rerun without kill → ready, single chunk set.
			pipe2, err := ingestion.NewPipeline(ingestion.Config{
				DB:     ingestion.AdaptStore(s),
				Jobs:   s.Jobs(),
				Embed:  emb,
				Vector: vec,
				Chunk:  ingestion.DefaultChunkConfig(),
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := pipe2.ProcessIndex(ctx(t), job, "test-worker"); err != nil {
				t.Fatalf("rerun: %v", err)
			}
			got, err := s.GetDocument(ctx(t), org.ID, doc.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != "ready" {
				t.Fatalf("status=%q after rerun", got.Status)
			}
			chunks, err := s.ListChunksByDocument(ctx(t), org.ID, doc.ID)
			if err != nil {
				t.Fatal(err)
			}
			indexes := map[int32]int{}
			for _, c := range chunks {
				indexes[c.ChunkIndex]++
			}
			for idx, n := range indexes {
				if n != 1 {
					t.Fatalf("duplicate chunk_index %d count=%d", idx, n)
				}
			}
			if len(chunks) == 0 {
				t.Fatal("expected chunks after rerun")
			}

			hits, err := vec.Query(ctx(t), vector.QueryRequest{
				OrgID:  org.ID,
				Vector: mustEmbedOne(t, emb, chunks[0].Content),
				TopK:   5,
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(hits) == 0 {
				t.Fatal("expected vectors after rerun")
			}
		})
	}
}

func TestPipelineOrgIsolation(t *testing.T) {
	s := openStore(t)
	orgA, _ := seedOrgAdmin(t, s, "iso-a-"+uuid.NewString()[:8])
	orgB, _ := seedOrgAdmin(t, s, "iso-b-"+uuid.NewString()[:8])
	docA := mustCreatePendingDoc(t, s, orgA.ID, "# A\n\nSecret alpha content.\n")
	docB := mustCreatePendingDoc(t, s, orgB.ID, "# B\n\nSecret beta content.\n")

	vec, err := memory.New(64)
	if err != nil {
		t.Fatal(err)
	}
	emb, err := fake.New(fake.Options{Dimensions: 64, MaxBatch: 8})
	if err != nil {
		t.Fatal(err)
	}
	pipe, err := ingestion.NewPipeline(ingestion.Config{
		DB:     ingestion.AdaptStore(s),
		Jobs:   s.Jobs(),
		Embed:  emb,
		Vector: vec,
		Chunk:  ingestion.DefaultChunkConfig(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := pipe.ProcessIndex(ctx(t), &jobs.Job{ID: uuid.New(), OrgID: orgA.ID, DocumentID: docA.ID}, "w"); err != nil {
		t.Fatal(err)
	}
	if err := pipe.ProcessIndex(ctx(t), &jobs.Job{ID: uuid.New(), OrgID: orgB.ID, DocumentID: docB.ID}, "w"); err != nil {
		t.Fatal(err)
	}

	chunksA, err := s.ListChunksByDocument(ctx(t), orgA.ID, docA.ID)
	if err != nil || len(chunksA) == 0 {
		t.Fatalf("chunksA=%v err=%v", chunksA, err)
	}
	q := mustEmbedOne(t, emb, chunksA[0].Content)
	hitsB, err := vec.Query(ctx(t), vector.QueryRequest{OrgID: orgB.ID, Vector: q, TopK: 10})
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range hitsB {
		if h.Metadata.OrgID == orgA.ID || h.ID == chunksA[0].ID {
			t.Fatalf("org B saw org A vector: %#v", h)
		}
	}
}

func TestPipelineProcessDelete(t *testing.T) {
	s := openStore(t)
	org, _ := seedOrgAdmin(t, s, "del-"+uuid.NewString()[:8])
	doc := mustCreatePendingDoc(t, s, org.ID, "# Bye\n\nDelete me please.\n")
	pipe := newTestPipeline(t, s, nil)
	job := &jobs.Job{ID: uuid.New(), OrgID: org.ID, DocumentID: doc.ID, Operation: jobs.OperationIndex}
	if err := pipe.ProcessIndex(ctx(t), job, "w"); err != nil {
		t.Fatal(err)
	}
	if err := pipe.ProcessDelete(ctx(t), &jobs.Job{ID: uuid.New(), OrgID: org.ID, DocumentID: doc.ID}, "w"); err != nil {
		t.Fatal(err)
	}
	_, err := s.GetDocument(ctx(t), org.ID, doc.ID)
	if err == nil {
		t.Fatal("document should be gone")
	}
	// Idempotent
	if err := pipe.ProcessDelete(ctx(t), &jobs.Job{ID: uuid.New(), OrgID: org.ID, DocumentID: doc.ID}, "w"); err != nil {
		t.Fatalf("idempotent delete: %v", err)
	}
}

func TestPipelinePermanentEmptyContent(t *testing.T) {
	s := openStore(t)
	org, _ := seedOrgAdmin(t, s, "empty-"+uuid.NewString()[:8])
	doc, err := s.CreateDocument(ctx(t), postgres.CreateDocumentParams{
		OrgID:       org.ID,
		SourceType:  "upload",
		Title:       "empty",
		RawContent:  "   \n\n",
		ContentHash: "empty-" + uuid.NewString(),
		Status:      "pending",
		Version:     1,
	})
	if err != nil {
		t.Fatal(err)
	}
	pipe := newTestPipeline(t, s, nil)
	err = pipe.ProcessIndex(ctx(t), &jobs.Job{ID: uuid.New(), OrgID: org.ID, DocumentID: doc.ID}, "w")
	if !ingestion.IsPermanent(err) {
		t.Fatalf("want permanent, got %v", err)
	}
	got, err := s.GetDocument(ctx(t), org.ID, doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "failed" {
		t.Fatalf("status=%q", got.Status)
	}
}

func newTestPipeline(t *testing.T, s *postgres.Store, after func(string) error) *ingestion.Pipeline {
	t.Helper()
	emb, err := fake.New(fake.Options{Dimensions: 64, MaxBatch: 8})
	if err != nil {
		t.Fatal(err)
	}
	vec, err := memory.New(64)
	if err != nil {
		t.Fatal(err)
	}
	pipe, err := ingestion.NewPipeline(ingestion.Config{
		DB:         ingestion.AdaptStore(s),
		Jobs:       s.Jobs(),
		Embed:      emb,
		Vector:     vec,
		Chunk:      ingestion.DefaultChunkConfig(),
		AfterStage: after,
	})
	if err != nil {
		t.Fatal(err)
	}
	return pipe
}

func mustCreatePendingDoc(t *testing.T, s *postgres.Store, orgID uuid.UUID, body string) postgres.Document {
	t.Helper()
	canonical, err := ingestion.Normalize(body)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := s.CreateDocument(ctx(t), postgres.CreateDocumentParams{
		OrgID:       orgID,
		SourceType:  "upload",
		Title:       "doc",
		RawContent:  canonical,
		ContentHash: ingestion.ContentHash(canonical) + "-" + uuid.NewString()[:8],
		Status:      "pending",
		Version:     1,
	})
	if err != nil {
		t.Fatalf("CreateDocument: %v", err)
	}
	return doc
}

func mustEmbedOne(t *testing.T, emb interface {
	Embed(context.Context, []string) ([][]float32, error)
}, text string) []float32 {
	t.Helper()
	vecs, err := emb.Embed(ctx(t), []string{text})
	if err != nil {
		t.Fatal(err)
	}
	return vecs[0]
}
