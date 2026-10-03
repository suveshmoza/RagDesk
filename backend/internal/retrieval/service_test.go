package retrieval_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding/fake"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector/memory"
)

func TestServiceRetrieveHappyPath(t *testing.T) {
	org := uuid.New()
	docID := uuid.New()
	chunkID := uuid.New()
	content := "Refund policy allows returns within fourteen days of purchase."

	emb, err := fake.New(fake.Options{Dimensions: 8})
	if err != nil {
		t.Fatal(err)
	}
	vec, err := memory.New(8)
	if err != nil {
		t.Fatal(err)
	}
	qv, err := emb.Embed(context.Background(), []string{content})
	if err != nil {
		t.Fatal(err)
	}
	if err := vec.Upsert(context.Background(), []vector.Record{{
		ID:     chunkID,
		Vector: qv[0],
		Metadata: vector.Metadata{
			ChunkID: chunkID, DocumentID: docID, OrgID: org,
			DocumentVersion: 1, ChunkerVersion: "heading-v1", EmbeddingModel: "fake-hash",
		},
	}}); err != nil {
		t.Fatal(err)
	}

	docs := &svcDocStore{
		chunks: map[uuid.UUID]postgres.Chunk{
			chunkID: {
				ID: chunkID, OrgID: org, DocumentID: docID,
				Content: content, ChunkIndex: 0, ChunkerVersion: "heading-v1",
			},
		},
		docs: map[uuid.UUID]postgres.Document{
			docID: {ID: docID, OrgID: org, Title: "Policy", Status: "ready", Version: 1},
		},
	}

	svc, err := retrieval.NewService(retrieval.ServiceDeps{
		Docs: docs, Embed: emb, Vector: vec,
		Config: config.Config{Provider: config.Provider{Vector: config.Vector{Dimension: 8}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	res, err := svc.Retrieve(context.Background(), retrieval.Request{
		OrgID:    org,
		Question: "What is the refund policy?",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Hits) != 1 || len(res.Selected) != 1 {
		t.Fatalf("hits=%d selected=%d", len(res.Hits), len(res.Selected))
	}
	if res.Hits[0].Rank != 1 || !res.Hits[0].Selected {
		t.Fatalf("hit=%+v", res.Hits[0])
	}
	if res.Hits[0].Content != content || res.Hits[0].DocumentTitle != "Policy" {
		t.Fatalf("trusted fields=%+v", res.Hits[0])
	}
	if res.EmbeddingModel == "" || res.TopK != 8 {
		t.Fatalf("meta model=%q topK=%d", res.EmbeddingModel, res.TopK)
	}
	if res.ContextCoverage <= 0 || res.ContextCoverage > 1 {
		t.Fatalf("coverage=%v", res.ContextCoverage)
	}
}

func TestServiceRetrieveEmpty(t *testing.T) {
	emb, err := fake.New(fake.Options{Dimensions: 4})
	if err != nil {
		t.Fatal(err)
	}
	vec, err := memory.New(4)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := retrieval.NewService(retrieval.ServiceDeps{
		Docs:   &svcDocStore{chunks: map[uuid.UUID]postgres.Chunk{}, docs: map[uuid.UUID]postgres.Document{}},
		Embed:  emb,
		Vector: vec,
		Config: config.Config{Provider: config.Provider{Vector: config.Vector{Dimension: 4}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.Retrieve(context.Background(), retrieval.Request{
		OrgID:    uuid.New(),
		Question: "anything",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Hits) != 0 || len(res.Selected) != 0 || res.ContextCoverage != 0 {
		t.Fatalf("res=%+v", res)
	}
}

func TestServiceRetrieveInvalidQuestion(t *testing.T) {
	emb, _ := fake.New(fake.Options{Dimensions: 4})
	vec, _ := memory.New(4)
	svc, err := retrieval.NewService(retrieval.ServiceDeps{
		Docs: &svcDocStore{}, Embed: emb, Vector: vec,
		Config: config.Config{
			Provider:  config.Provider{Vector: config.Vector{Dimension: 4}},
			Retrieval: config.Retrieval{MaxQuestionChars: 10},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Retrieve(context.Background(), retrieval.Request{
		OrgID:    uuid.New(),
		Question: "this question is way too long for the limit",
	})
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
	}
}

func TestServiceRetrieveObservabilityNoLeak(t *testing.T) {
	org := uuid.New()
	docID := uuid.New()
	chunkID := uuid.New()
	secretQ := "SECRET_QUESTION_TEXT_XYZ"
	secretBody := "SECRET_CHUNK_BODY_XYZ"

	emb, _ := fake.New(fake.Options{Dimensions: 4})
	vec, _ := memory.New(4)
	qv, _ := emb.Embed(context.Background(), []string{secretBody})
	_ = vec.Upsert(context.Background(), []vector.Record{{
		ID: chunkID, Vector: qv[0],
		Metadata: vector.Metadata{ChunkID: chunkID, DocumentID: docID, OrgID: org, DocumentVersion: 1},
	}})

	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	svc, err := retrieval.NewService(retrieval.ServiceDeps{
		Docs: &svcDocStore{
			chunks: map[uuid.UUID]postgres.Chunk{
				chunkID: {ID: chunkID, OrgID: org, DocumentID: docID, Content: secretBody},
			},
			docs: map[uuid.UUID]postgres.Document{
				docID: {ID: docID, OrgID: org, Title: "T", Status: "ready", Version: 1},
			},
		},
		Embed:  emb,
		Vector: vec,
		Config: config.Config{Provider: config.Provider{Vector: config.Vector{Dimension: 4}}},
		Log:    log,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.Retrieve(context.Background(), retrieval.Request{OrgID: org, Question: secretQ})
	if err != nil {
		t.Fatal(err)
	}
	logged := buf.String()
	if !strings.Contains(logged, "retrieval_stage_duration_seconds") {
		t.Fatalf("missing stage metric logs: %s", logged)
	}
	if !strings.Contains(logged, `"stage":"embed"`) || !strings.Contains(logged, `"stage":"search"`) {
		t.Fatalf("missing stages: %s", logged)
	}
	if !strings.Contains(logged, "retrieval_hits_total") || !strings.Contains(logged, "retrieval_selected_total") {
		t.Fatalf("missing totals: %s", logged)
	}
	if strings.Contains(logged, secretQ) || strings.Contains(logged, secretBody) {
		t.Fatal("question or chunk body leaked into logs")
	}
	if !strings.Contains(logged, org.String()) {
		t.Fatal("expected org_id in logs")
	}
}

func TestServiceRetrieveEmptyEmitsEmptyTotal(t *testing.T) {
	emb, _ := fake.New(fake.Options{Dimensions: 4})
	vec, _ := memory.New(4)
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	svc, _ := retrieval.NewService(retrieval.ServiceDeps{
		Docs:  &svcDocStore{chunks: map[uuid.UUID]postgres.Chunk{}, docs: map[uuid.UUID]postgres.Document{}},
		Embed: emb, Vector: vec,
		Config: config.Config{Provider: config.Provider{Vector: config.Vector{Dimension: 4}}},
		Log:    log,
	})
	_, err := svc.Retrieve(context.Background(), retrieval.Request{OrgID: uuid.New(), Question: "q"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "retrieval_empty_total") {
		t.Fatalf("missing empty total: %s", buf.String())
	}
}

func TestServiceRetrievePersistRequiresQueryStore(t *testing.T) {
	emb, _ := fake.New(fake.Options{Dimensions: 4})
	vec, _ := memory.New(4)
	svc, _ := retrieval.NewService(retrieval.ServiceDeps{
		Docs:  &svcDocStore{chunks: map[uuid.UUID]postgres.Chunk{}, docs: map[uuid.UUID]postgres.Document{}},
		Embed: emb, Vector: vec,
		Config: config.Config{Provider: config.Provider{Vector: config.Vector{Dimension: 4}}},
	})
	qid := uuid.New()
	_, err := svc.Retrieve(context.Background(), retrieval.Request{
		OrgID: uuid.New(), Question: "q", QueryID: &qid,
	})
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
	}
}

func TestServiceRetrieveWithPersist(t *testing.T) {
	org := uuid.New()
	docID := uuid.New()
	chunkID := uuid.New()
	qid := uuid.New()
	content := "shipping takes three days"

	emb, _ := fake.New(fake.Options{Dimensions: 4})
	vec, _ := memory.New(4)
	qv, _ := emb.Embed(context.Background(), []string{content})
	_ = vec.Upsert(context.Background(), []vector.Record{{
		ID: chunkID, Vector: qv[0],
		Metadata: vector.Metadata{ChunkID: chunkID, DocumentID: docID, OrgID: org, DocumentVersion: 1},
	}})

	store := &svcFullStore{
		svcDocStore: svcDocStore{
			chunks: map[uuid.UUID]postgres.Chunk{
				chunkID: {ID: chunkID, OrgID: org, DocumentID: docID, Content: content},
			},
			docs: map[uuid.UUID]postgres.Document{
				docID: {ID: docID, OrgID: org, Title: "Ship", Status: "ready", Version: 1},
			},
		},
		query: postgres.Query{ID: qid, OrgID: org},
	}

	svc, err := retrieval.NewService(retrieval.ServiceDeps{
		Docs: store, Queries: store, Embed: emb, Vector: vec,
		Config: config.Config{
			Provider:  config.Provider{Vector: config.Vector{Dimension: 4}},
			Retrieval: config.Retrieval{EmbedTimeout: time.Second},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.Retrieve(context.Background(), retrieval.Request{
		OrgID: org, Question: "shipping times", QueryID: &qid,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(store.replaced) != 1 || len(store.replaced[0]) != 1 {
		t.Fatalf("persist=%v", store.replaced)
	}
	if len(res.Selected) != 1 {
		t.Fatalf("selected=%d", len(res.Selected))
	}
}

type svcDocStore struct {
	chunks map[uuid.UUID]postgres.Chunk
	docs   map[uuid.UUID]postgres.Document
}

func (f *svcDocStore) GetChunksByIDs(_ context.Context, orgID uuid.UUID, ids []uuid.UUID) ([]postgres.Chunk, error) {
	var out []postgres.Chunk
	for _, id := range ids {
		c, ok := f.chunks[id]
		if !ok || c.OrgID != orgID {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func (f *svcDocStore) GetDocument(_ context.Context, orgID, id uuid.UUID) (postgres.Document, error) {
	d, ok := f.docs[id]
	if !ok || d.OrgID != orgID {
		return postgres.Document{}, store.ErrNotFound
	}
	return d, nil
}

type svcFullStore struct {
	svcDocStore
	query    postgres.Query
	replaced [][]postgres.InsertQueryRetrievalsParams
}

func (f *svcFullStore) GetQuery(_ context.Context, orgID, id uuid.UUID) (postgres.Query, error) {
	if f.query.ID != id || f.query.OrgID != orgID {
		return postgres.Query{}, store.ErrNotFound
	}
	return f.query, nil
}

func (f *svcFullStore) ReplaceQueryRetrievals(_ context.Context, _ uuid.UUID, rows []postgres.InsertQueryRetrievalsParams) error {
	cp := make([]postgres.InsertQueryRetrievalsParams, len(rows))
	copy(cp, rows)
	f.replaced = append(f.replaced, cp)
	return nil
}
