//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	embedfake "github.com/suveshmoza/ragdesk/backend/internal/embedding/fake"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
	llmfake "github.com/suveshmoza/ragdesk/backend/internal/llm/fake"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector/memory"
)

func TestQuerySSEHappyPath(t *testing.T) {
	s := openStore(t)
	slug := "q-ok-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	user := seedOrgAdminWithPassword(t, s, slug, email, password)
	orgID := mustOrgID(t, s, slug)

	content := "Refund policy allows returns within fourteen days of purchase."
	doc := mustCreateDocStatus(t, s, orgID, "Policy", content, "ready")
	chunkID := mustInsertChunkFull(t, s, orgID, doc.ID, "Refunds", content, 0)

	question := "What is the refund policy?"
	mux := newQueryMux(t, s, question, chunkID, orgID, doc.ID)
	session, csrf := loginSessionCSRF(t, mux, slug, email, password)

	rec := postQuery(t, mux, session, csrf, question)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	events := parseSSE(t, rec.Body.String())
	if events[0].Event != "meta" {
		t.Fatalf("first=%+v", events[0])
	}
	if events[0].Data["abstained"] == true {
		t.Fatalf("unexpected abstain: %+v", events[0].Data)
	}
	qid, _ := events[0].Data["query_id"].(string)
	if qid == "" {
		t.Fatal("missing query_id")
	}

	var tokens strings.Builder
	var sawDone, sawCite bool
	for _, e := range events {
		switch e.Event {
		case "token":
			tokens.WriteString(e.Data["text"].(string))
		case "citation":
			sawCite = true
			if e.Data["chunk_id"] != chunkID.String() {
				t.Fatalf("citation=%+v", e.Data)
			}
		case "done":
			sawDone = true
			if e.Data["status"] != "completed" {
				t.Fatalf("done=%+v", e.Data)
			}
			if v, ok := e.Data["citation_correctness"].(float64); !ok || v != 1 {
				t.Fatalf("citation_correctness=%v", e.Data["citation_correctness"])
			}
		case "error":
			t.Fatalf("unexpected error event %+v", e.Data)
		}
	}
	if !sawDone {
		t.Fatal("missing done")
	}
	if tokens.String() == "" {
		t.Fatal("empty tokens")
	}
	if !sawCite {
		t.Fatal("expected citation event")
	}

	q, err := s.GetQuery(ctx(t), orgID, uuid.MustParse(qid))
	if err != nil {
		t.Fatal(err)
	}
	if q.Status != "completed" || !q.UserID.Valid || uuid.UUID(q.UserID.Bytes) != user.ID {
		t.Fatalf("query=%+v", q)
	}
	if q.Answer == nil || *q.Answer == "" {
		t.Fatal("missing persisted answer")
	}
}

func TestQuerySSEDiscardsFabricatedCitation(t *testing.T) {
	s := openStore(t)
	slug := "q-cite-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)
	orgID := mustOrgID(t, s, slug)

	content := "Shipping takes three to five business days."
	doc := mustCreateDocStatus(t, s, orgID, "Shipping", content, "ready")
	chunkID := mustInsertChunkFull(t, s, orgID, doc.ID, "Times", content, 0)

	question := "How long is shipping?"
	fabricated := uuid.MustParse("99999999-9999-9999-9999-999999999999")
	mux := newQueryMuxWithAnswer(t, s, question, chunkID, orgID, doc.ID,
		"Ships in 3-5 days [cite:"+fabricated.String()+"] and also [cite:"+chunkID.String()+"].")
	session, csrf := loginSessionCSRF(t, mux, slug, email, password)

	rec := postQuery(t, mux, session, csrf, question)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	events := parseSSE(t, rec.Body.String())
	var citeIDs []string
	var discarded float64
	var correctness float64
	for _, e := range events {
		switch e.Event {
		case "citation":
			citeIDs = append(citeIDs, e.Data["chunk_id"].(string))
			if title, _ := e.Data["title"].(string); title != "Shipping" {
				t.Fatalf("title must come from DB, got %q", title)
			}
		case "done":
			correctness, _ = e.Data["citation_correctness"].(float64)
			discarded, _ = e.Data["citations_discarded"].(float64)
		}
	}
	if len(citeIDs) != 1 || citeIDs[0] != chunkID.String() {
		t.Fatalf("citeIDs=%v want only %s", citeIDs, chunkID)
	}
	for _, id := range citeIDs {
		if id == fabricated.String() {
			t.Fatal("fabricated citation must not be emitted")
		}
	}
	if correctness != 0.5 || discarded != 1 {
		t.Fatalf("correctness=%v discarded=%v", correctness, discarded)
	}
}

func TestQuerySSEAbstain(t *testing.T) {
	s := openStore(t)
	slug := "q-abs-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)
	orgID := mustOrgID(t, s, slug)

	mux := newQueryMux(t, s, "", uuid.Nil, orgID, uuid.Nil)
	session, csrf := loginSessionCSRF(t, mux, slug, email, password)

	rec := postQuery(t, mux, session, csrf, "What is the refund policy?")
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	events := parseSSE(t, rec.Body.String())
	if events[0].Event != "meta" || events[0].Data["abstained"] != true {
		t.Fatalf("meta=%+v", events[0])
	}
	var sawDone bool
	var text strings.Builder
	for _, e := range events {
		if e.Event == "token" {
			text.WriteString(e.Data["text"].(string))
		}
		if e.Event == "done" {
			sawDone = true
			if e.Data["abstained"] != true {
				t.Fatalf("done=%+v", e.Data)
			}
		}
	}
	if !sawDone || text.String() != generation.AbstentionMessage {
		t.Fatalf("text=%q done=%v", text.String(), sawDone)
	}
	qid := uuid.MustParse(events[0].Data["query_id"].(string))
	q, err := s.GetQuery(ctx(t), orgID, qid)
	if err != nil {
		t.Fatal(err)
	}
	if q.Status != "completed" || q.Answer == nil || *q.Answer != generation.AbstentionMessage {
		t.Fatalf("query=%+v", q)
	}
}

func TestQuerySSEMidStreamFailure(t *testing.T) {
	s := openStore(t)
	slug := "q-fail-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)
	orgID := mustOrgID(t, s, slug)

	content := "Office hours are nine to five on weekdays."
	doc := mustCreateDocStatus(t, s, orgID, "Hours", content, "ready")
	chunkID := mustInsertChunkFull(t, s, orgID, doc.ID, "", content, 0)

	question := "When are hours? SCRIPT:stream_fail"
	mux := newQueryMux(t, s, question, chunkID, orgID, doc.ID)
	session, csrf := loginSessionCSRF(t, mux, slug, email, password)

	rec := postQuery(t, mux, session, csrf, question)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	events := parseSSE(t, rec.Body.String())
	var sawError, sawToken bool
	for _, e := range events {
		if e.Event == "token" {
			sawToken = true
		}
		if e.Event == "error" {
			sawError = true
			if e.Data["code"] != "provider_unavailable" {
				t.Fatalf("error=%+v", e.Data)
			}
		}
	}
	if !sawToken || !sawError {
		t.Fatalf("token=%v error=%v events=%+v", sawToken, sawError, events)
	}
	qid := uuid.MustParse(events[0].Data["query_id"].(string))
	q, err := s.GetQuery(ctx(t), orgID, qid)
	if err != nil {
		t.Fatal(err)
	}
	if q.Status != "failed" {
		t.Fatalf("status=%s", q.Status)
	}
}

func TestQuerySSECancelOnDisconnect(t *testing.T) {
	s := openStore(t)
	slug := "q-cancel-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)
	orgID := mustOrgID(t, s, slug)

	content := "Parking is free for visitors after 6pm."
	doc := mustCreateDocStatus(t, s, orgID, "Parking", content, "ready")
	chunkID := mustInsertChunkFull(t, s, orgID, doc.ID, "", content, 0)

	question := "Parking? SCRIPT:timeout"
	mux := newQueryMux(t, s, question, chunkID, orgID, doc.ID)
	session, csrf := loginSessionCSRF(t, mux, slug, email, password)

	body, _ := json.Marshal(map[string]string{"question": question})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/queries", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(auth.CSRFCookieHeader, csrf)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	req.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: csrf})
	ctxCancel, cancel := context.WithCancel(req.Context())
	req = req.WithContext(ctxCancel)

	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		mux.ServeHTTP(rec, req)
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not return after cancel")
	}

	events := parseSSELenient(rec.Body.String())
	if len(events) == 0 {
		t.Fatalf("no events body=%q", rec.Body.String())
	}
	qid := uuid.MustParse(events[0].Data["query_id"].(string))
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		q, err := s.GetQuery(ctx(t), orgID, qid)
		if err != nil {
			t.Fatal(err)
		}
		if q.Status == "cancelled" {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	q, _ := s.GetQuery(ctx(t), orgID, qid)
	t.Fatalf("want cancelled, got status=%s code=%v", q.Status, q.ErrorCode)
}

// newQueryMux builds an API mux with fake emb/llm and an in-memory vector index.
// When seedQuestion is non-empty, its embedding is upserted for chunkID so retrieval
// scores ~1.0 for that exact question (hash embeddings are otherwise orthogonal).
func newQueryMux(t *testing.T, s *postgres.Store, seedQuestion string, chunkID, orgID, docID uuid.UUID) http.Handler {
	t.Helper()
	cite := chunkID.String()
	if chunkID == uuid.Nil {
		cite = uuid.New().String()
	}
	return newQueryMuxWithAnswer(t, s, seedQuestion, chunkID, orgID, docID,
		"Returns are allowed within fourteen days. [cite:"+cite+"]")
}

func newQueryMuxWithAnswer(t *testing.T, s *postgres.Store, seedQuestion string, chunkID, orgID, docID uuid.UUID, answer string) http.Handler {
	t.Helper()
	const dim = 8
	emb, err := embedfake.New(embedfake.Options{Dimensions: dim})
	if err != nil {
		t.Fatal(err)
	}
	vec, err := memory.New(dim)
	if err != nil {
		t.Fatal(err)
	}
	if seedQuestion != "" && chunkID != uuid.Nil {
		vecs, err := emb.Embed(context.Background(), []string{seedQuestion})
		if err != nil {
			t.Fatal(err)
		}
		if err := vec.Upsert(context.Background(), []vector.Record{{
			ID:     chunkID,
			Vector: vecs[0],
			Metadata: vector.Metadata{
				ChunkID: chunkID, DocumentID: docID, OrgID: orgID,
				DocumentVersion: 1, ChunkerVersion: "heading-v1", EmbeddingModel: "fake-hash",
			},
		}}); err != nil {
			t.Fatal(err)
		}
	}

	cfg := config.Config{
		AppEnv:   "test",
		LogLevel: "info",
		Shutdown: time.Second,
		HTTP:     config.HTTP{Addr: ":8080"},
		Provider: config.Provider{Vector: config.Vector{Dimension: dim}},
		Retrieval: config.Retrieval{
			MaxQuestionChars:   4000,
			TopK:               8,
			MaxContextChunks:   6,
			ContextTokenBudget: 3000,
		},
		Generation: config.Generation{
			PromptVersion:            "grounded-v1",
			AnswerabilityMinCoverage: 0,
			AnswerabilityMinTopScore: 0,
			MaxTokens:                128,
		},
	}
	docs := retrieval.AdaptStore(s)
	ret, err := retrieval.NewService(retrieval.ServiceDeps{
		Docs:    docs,
		Queries: docs,
		Embed:   emb,
		Vector:  vec,
		Config:  cfg,
		Log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	asm, err := generation.NewAssembler(cfg)
	if err != nil {
		t.Fatal(err)
	}
	llm := llmfake.New(llmfake.Options{DefaultText: answer})
	pipeline := &httpapi.QueryPipeline{Retrieve: ret, Assemble: asm, LLM: llm}
	return httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, s, pipeline)
}

func postQuery(t *testing.T, mux http.Handler, session, csrf, question string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(map[string]string{"question": question})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/queries", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(auth.CSRFCookieHeader, csrf)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	req.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: csrf})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

type sseEvent struct {
	Event string
	Data  map[string]any
}

func parseSSE(t *testing.T, raw string) []sseEvent {
	t.Helper()
	events := parseSSELenient(raw)
	if len(events) == 0 {
		t.Fatalf("no SSE events in %q", raw)
	}
	return events
}

func parseSSELenient(raw string) []sseEvent {
	var out []sseEvent
	var curEvent string
	var dataLines []string
	flush := func() {
		if curEvent == "" && len(dataLines) == 0 {
			return
		}
		payload := strings.Join(dataLines, "\n")
		m := map[string]any{}
		_ = json.Unmarshal([]byte(payload), &m)
		out = append(out, sseEvent{Event: curEvent, Data: m})
		curEvent = ""
		dataLines = nil
	}
	for _, line := range strings.Split(raw, "\n") {
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, "event:") {
			curEvent = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			continue
		}
		if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	flush()
	return out
}
