//go:build integration

package integration

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestFeedbackUpsert(t *testing.T) {
	s := openStore(t)
	slug := "fb-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	user := seedOrgAdminWithPassword(t, s, slug, email, password)
	orgID := mustOrgID(t, s, slug)

	q, err := s.CreateQuery(ctx(t), postgres.CreateQueryParams{
		OrgID:         orgID,
		UserID:        user.ID,
		Origin:        "live",
		Question:      "q",
		Status:        "completed",
		LlmProvider:   "fake",
		LlmModel:      "fake",
		PromptVersion: "grounded-v1",
	})
	if err != nil {
		t.Fatal(err)
	}

	cfg := config.Config{
		HTTP: config.HTTP{Addr: ":8080"}, AppEnv: "test", LogLevel: "info", Shutdown: time.Second,
	}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, s, nil)
	session, csrf := loginSessionCSRF(t, mux, slug, email, password)

	body, _ := json.Marshal(map[string]any{"rating": 1, "comment": "helpful"})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/queries/"+q.ID.String()+"/feedback", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(auth.CSRFCookieHeader, csrf)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	req.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: csrf})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	body2, _ := json.Marshal(map[string]any{"rating": -1})
	req2 := httptest.NewRequest(http.MethodPut, "/api/v1/queries/"+q.ID.String()+"/feedback", bytes.NewReader(body2))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(auth.CSRFCookieHeader, csrf)
	req2.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	req2.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: csrf})
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("status=%d", rec2.Code)
	}
	fb, err := s.GetFeedback(ctx(t), q.ID, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fb.Rating != -1 {
		t.Fatalf("rating=%d", fb.Rating)
	}
}
