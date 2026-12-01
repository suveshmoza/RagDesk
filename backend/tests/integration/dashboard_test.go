//go:build integration

package integration

import (
	"encoding/json/v2"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/dashboard"
	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestDashboardSummaryExcludesEvalAndNullsSmallSamples(t *testing.T) {
	s := openStore(t)
	slug := "dash-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	user := seedOrgAdminWithPassword(t, s, slug, email, password)
	orgID := mustOrgID(t, s, slug)

	now := time.Now().UTC()
	fp := dashboard.QuestionFingerprint("why is billing broken?")

	live, err := s.CreateQuery(ctx(t), postgres.CreateQueryParams{
		OrgID: orgID, UserID: user.ID, Origin: "live", Question: "why is billing broken?",
		Status: "streaming", LlmProvider: "fake", LlmModel: "fake", PromptVersion: "grounded-v1",
		QuestionFingerprint: fp,
	})
	if err != nil {
		t.Fatal(err)
	}
	score := 0.1
	latency := int32(1200)
	if err := s.FinishQuery(ctx(t), postgres.FinishQueryParams{
		OrgID: orgID, ID: live.ID, Status: "completed", Answer: strPtr("nope"),
		PromptTokens: 100, CompletionTokens: 50, LatencyMs: &latency,
		AnswerabilityScore: &score, Abstained: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpsertFeedback(ctx(t), postgres.UpsertFeedbackParams{
		QueryID: live.ID, UserID: user.ID, Rating: -1,
	}); err != nil {
		t.Fatal(err)
	}

	evalQ, err := s.CreateQuery(ctx(t), postgres.CreateQueryParams{
		OrgID: orgID, UserID: user.ID, Origin: "eval", Question: "eval only",
		Status: "streaming", LlmProvider: "fake", LlmModel: "fake", PromptVersion: "grounded-v1",
		QuestionFingerprint: dashboard.QuestionFingerprint("eval only"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.FinishQuery(ctx(t), postgres.FinishQueryParams{
		OrgID: orgID, ID: evalQ.ID, Status: "completed", Answer: strPtr("eval"),
		PromptTokens: 999, CompletionTokens: 999, LatencyMs: &latency, Abstained: false,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpsertFeedback(ctx(t), postgres.UpsertFeedbackParams{
		QueryID: evalQ.ID, UserID: user.ID, Rating: 1,
	}); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		HTTP: config.HTTP{Addr: ":8080"}, AppEnv: "test", LogLevel: "info", Shutdown: time.Second,
		Dashboard: config.Dashboard{
			MinSample: 10, MaxRangeDays: 90, LowAnswerability: 0.35,
			CostPromptUSDPer1M: 1, CostCompletionUSDPer1M: 2,
		},
	}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, s, nil)
	session, _ := loginSessionCSRF(t, mux, slug, email, password)

	from := now.Add(-24 * time.Hour).Format(time.RFC3339)
	to := now.Add(time.Hour).Format(time.RFC3339)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/summary?from="+from+"&to="+to+"&tz=UTC", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	qv := body["query_volume"].(map[string]any)
	if int(qv["total"].(float64)) != 1 {
		t.Fatalf("query_volume.total=%v (eval leaked?)", qv["total"])
	}
	fb := body["feedback"].(map[string]any)
	if fb["thumbs_up_rate"] != nil {
		t.Fatalf("expected null thumbs_up_rate for small sample, got %v", fb["thumbs_up_rate"])
	}
	if fb["sufficient_sample"] != false {
		t.Fatalf("sufficient_sample=%v", fb["sufficient_sample"])
	}
	cost := body["cost_estimate"].(map[string]any)
	gotUSD := cost["estimated_usd"].(float64)
	wantUSD := 100.0/1_000_000*1 + 50.0/1_000_000*2
	if gotUSD < wantUSD-1e-12 || gotUSD > wantUSD+1e-12 {
		t.Fatalf("estimated_usd=%v want %v", gotUSD, wantUSD)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/knowledge-gaps?from="+from+"&to="+to, nil)
	req2.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("gaps status=%d body=%s", rec2.Code, rec2.Body.String())
	}
	var gaps map[string]any
	if err := json.Unmarshal(rec2.Body.Bytes(), &gaps); err != nil {
		t.Fatal(err)
	}
	items := gaps["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("items=%d", len(items))
	}
	item := items[0].(map[string]any)
	if item["example_question"] != "why is billing broken?" {
		t.Fatalf("example_question=%v", item["example_question"])
	}
	if item["fingerprint"] != fp {
		t.Fatalf("fingerprint=%v", item["fingerprint"])
	}
}

func TestDashboardKnowledgeGapsHidesQuestionForMember(t *testing.T) {
	s := openStore(t)
	slug := "dashm-" + uuid.NewString()[:8]
	adminEmail := "admin@" + slug + ".test"
	memberEmail := "member@" + slug + ".test"
	password := "integration-login-password"
	admin := seedOrgAdminWithPassword(t, s, slug, adminEmail, password)
	orgID := mustOrgID(t, s, slug)
	_ = seedMemberWithPassword(t, s, orgID, memberEmail, password)

	fp := dashboard.QuestionFingerprint("missing refund policy")
	q, err := s.CreateQuery(ctx(t), postgres.CreateQueryParams{
		OrgID: orgID, UserID: admin.ID, Origin: "live", Question: "missing refund policy",
		Status: "streaming", LlmProvider: "fake", LlmModel: "fake", PromptVersion: "grounded-v1",
		QuestionFingerprint: fp,
	})
	if err != nil {
		t.Fatal(err)
	}
	score := 0.05
	if err := s.FinishQuery(ctx(t), postgres.FinishQueryParams{
		OrgID: orgID, ID: q.ID, Status: "completed", Abstained: true,
		AnswerabilityScore: &score,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpsertFeedback(ctx(t), postgres.UpsertFeedbackParams{
		QueryID: q.ID, UserID: admin.ID, Rating: -1,
	}); err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		HTTP: config.HTTP{Addr: ":8080"}, AppEnv: "test", LogLevel: "info", Shutdown: time.Second,
		Dashboard: config.Dashboard{MinSample: 10, MaxRangeDays: 90, LowAnswerability: 0.35},
	}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, s, nil)
	session, _ := loginSessionCSRF(t, mux, slug, memberEmail, password)

	now := time.Now().UTC()
	from := now.Add(-time.Hour).Format(time.RFC3339)
	to := now.Add(time.Hour).Format(time.RFC3339)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/knowledge-gaps?from="+from+"&to="+to, nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	item := body["items"].([]any)[0].(map[string]any)
	if _, ok := item["example_question"]; ok {
		t.Fatalf("member must not see example_question: %#v", item)
	}
}

func TestDashboardAggregateIndexesExistAndAreUsable(t *testing.T) {
	s := openStore(t)
	org, user := seedOrgAdmin(t, s, "plan-"+uuid.NewString()[:8])

	for i := 0; i < 50; i++ {
		q, err := s.CreateQuery(ctx(t), postgres.CreateQueryParams{
			OrgID: org.ID, UserID: user.ID, Origin: "live",
			Question: "q", Status: "streaming", LlmProvider: "fake", LlmModel: "fake",
			PromptVersion: "grounded-v1", QuestionFingerprint: dashboard.QuestionFingerprint("q"),
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.FinishQuery(ctx(t), postgres.FinishQueryParams{
			OrgID: org.ID, ID: q.ID, Status: "completed",
		}); err != nil {
			t.Fatal(err)
		}
	}

	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	pool, err := postgres.OpenPool(ctx(t), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	var idxCount int
	if err := pool.QueryRow(ctx(t), `
		SELECT count(*) FROM pg_indexes
		WHERE indexname IN (
			'queries_org_origin_created_at_idx',
			'queries_org_origin_fingerprint_idx',
			'feedback_query_id_rating_idx'
		)`).Scan(&idxCount); err != nil {
		t.Fatal(err)
	}
	if idxCount != 3 {
		t.Fatalf("dashboard indexes present=%d want 3", idxCount)
	}

	tx, err := pool.Begin(ctx(t))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx(t)) }()
	if _, err := tx.Exec(ctx(t), `SET LOCAL enable_seqscan = off`); err != nil {
		t.Fatal(err)
	}
	rows, err := tx.Query(ctx(t), `
		EXPLAIN (FORMAT TEXT)
		SELECT count(*) FROM queries
		WHERE org_id = $1 AND origin = 'live'
		  AND created_at >= now() - interval '7 days'
		  AND created_at < now() + interval '1 hour'`, org.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(line)
		plan.WriteByte('\n')
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	text := plan.String()
	if !strings.Contains(text, "queries_org_origin_created_at_idx") && !strings.Contains(text, "Index") {
		t.Fatalf("expected index-backed plan, got:\n%s", text)
	}
}

func strPtr(s string) *string { return &s }
