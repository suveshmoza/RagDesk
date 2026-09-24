//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/config"
	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestCreateDocumentHappyPath(t *testing.T) {
	s := openStore(t)
	slug := "doc-create-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)
	mux := newAuthMux(s)
	session, csrf := loginSessionCSRF(t, mux, slug, email, password)

	rec := postDocumentUpload(t, mux, session, csrf, "guide.md", "text/markdown", "# Hello\n\nWorld", "Guide")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "pending" || body["document_id"] == nil || body["job_id"] == nil {
		t.Fatalf("body = %#v", body)
	}

	docID, err := uuid.Parse(body["document_id"].(string))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := s.GetDocument(ctx(t), mustOrgID(t, s, slug), docID)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Status != "pending" || doc.Title != "Guide" {
		t.Fatalf("doc = %#v", doc)
	}
}

func TestCreateDocumentDuplicateHashConflict(t *testing.T) {
	s := openStore(t)
	slug := "doc-dup-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)
	mux := newAuthMux(s)
	session, csrf := loginSessionCSRF(t, mux, slug, email, password)

	content := "# Same\ncontent " + uuid.NewString()
	first := postDocumentUpload(t, mux, session, csrf, "a.md", "text/markdown", content, "A")
	if first.Code != http.StatusAccepted {
		t.Fatalf("first status = %d", first.Code)
	}
	second := postDocumentUpload(t, mux, session, csrf, "b.md", "text/markdown", content, "B")
	if second.Code != http.StatusConflict {
		t.Fatalf("second status = %d body=%s", second.Code, second.Body.String())
	}
	var body map[string]any
	_ = json.Unmarshal(second.Body.Bytes(), &body)
	if body["error"] != "conflict" || body["document_id"] == nil {
		t.Fatalf("body = %#v", body)
	}
}

func TestCreateDocumentUnsupportedAndAuthz(t *testing.T) {
	s := openStore(t)
	slug := "doc-authz-" + uuid.NewString()[:8]
	adminEmail := "admin@" + slug + ".test"
	memberEmail := "member@" + slug + ".test"
	password := "integration-login-password"
	admin := seedOrgAdminWithPassword(t, s, slug, adminEmail, password)
	seedMemberWithPassword(t, s, admin.OrgID, memberEmail, password)
	mux := newAuthMux(s)

	adminSession, adminCSRF := loginSessionCSRF(t, mux, slug, adminEmail, password)
	pdf := postDocumentUpload(t, mux, adminSession, adminCSRF, "x.pdf", "application/pdf", "%PDF", "X")
	if pdf.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("pdf status = %d", pdf.Code)
	}

	memberSession, memberCSRF := loginSessionCSRF(t, mux, slug, memberEmail, password)
	member := postDocumentUpload(t, mux, memberSession, memberCSRF, "a.md", "text/markdown", "# m", "M")
	if member.Code != http.StatusForbidden {
		t.Fatalf("member status = %d", member.Code)
	}

	anon := postDocumentUpload(t, mux, "", "", "a.md", "text/markdown", "# a", "A")
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anon status = %d", anon.Code)
	}

	noCSRF := postDocumentUpload(t, mux, adminSession, "", "a.md", "text/markdown", "# c", "C")
	if noCSRF.Code != http.StatusForbidden {
		t.Fatalf("no csrf status = %d", noCSRF.Code)
	}
}

func TestCreateDocumentOversized(t *testing.T) {
	s := openStore(t)
	slug := "doc-big-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)

	cfg := config.Config{
		HTTPAddr:        ":8080",
		AppEnv:          "test",
		LogLevel:        "info",
		ShutdownTimeout: 0,
		MaxUploadBytes:  64,
	}
	mux := newAuthMuxWithConfig(s, cfg)
	session, csrf := loginSessionCSRF(t, mux, slug, email, password)

	rec := postDocumentUpload(t, mux, session, csrf, "big.txt", "text/plain", strings.Repeat("a", 128), "Big")
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestListDeleteRetryDocuments(t *testing.T) {
	s := openStore(t)
	slug := "doc-flow-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)
	mux := newAuthMux(s)
	session, csrf := loginSessionCSRF(t, mux, slug, email, password)

	create := postDocumentUpload(t, mux, session, csrf, "a.md", "text/markdown", "# Flow\n"+uuid.NewString(), "Flow")
	var created map[string]any
	_ = json.Unmarshal(create.Body.Bytes(), &created)
	docID := created["document_id"].(string)

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/admin/documents?status=pending", nil)
	listReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d", listRec.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/documents/"+docID, nil)
	getReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	getRec := httptest.NewRecorder()
	mux.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get status = %d", getRec.Code)
	}
	var got map[string]any
	_ = json.Unmarshal(getRec.Body.Bytes(), &got)
	if _, ok := got["raw_content"]; ok {
		t.Fatal("raw_content must be omitted by default")
	}

	orgID := mustOrgID(t, s, slug)
	id, _ := uuid.Parse(docID)
	if err := s.UpdateDocumentStatus(ctx(t), orgID, id, "failed"); err != nil {
		t.Fatal(err)
	}

	retryReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/documents/"+docID+"/retry", nil)
	retryReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	retryReq.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: csrf})
	retryReq.Header.Set(auth.CSRFCookieHeader, csrf)
	retryRec := httptest.NewRecorder()
	mux.ServeHTTP(retryRec, retryReq)
	if retryRec.Code != http.StatusAccepted {
		t.Fatalf("retry status = %d body=%s", retryRec.Code, retryRec.Body.String())
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/documents/"+docID, nil)
	delReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	delReq.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: csrf})
	delReq.Header.Set(auth.CSRFCookieHeader, csrf)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusAccepted {
		t.Fatalf("delete status = %d body=%s", delRec.Code, delRec.Body.String())
	}
	doc, err := s.GetDocument(ctx(t), orgID, id)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Status != "deleting" {
		t.Fatalf("status = %s", doc.Status)
	}
}

func loginSessionCSRF(t *testing.T, mux http.Handler, orgSlug, email, password string) (session, csrf string) {
	t.Helper()
	rec := postLogin(t, mux, orgSlug, email, password)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d body=%s", rec.Code, rec.Body.String())
	}
	session = cookieValue(t, rec, auth.SessionCookieName)
	csrf = cookieValue(t, rec, auth.CSRFCookieName)
	if session == "" || csrf == "" {
		t.Fatal("missing cookies")
	}
	return session, csrf
}

func postDocumentUpload(t *testing.T, mux http.Handler, session, csrf, filename, contentType, content, title string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("title", title)
	part, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(part, content); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/documents", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	// Override part content-type isn't easy via CreateFormFile; allowedUpload trusts extension.
	_ = contentType
	if session != "" {
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	}
	if csrf != "" {
		req.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: csrf})
		req.Header.Set(auth.CSRFCookieHeader, csrf)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func mustOrgID(t *testing.T, s *postgres.Store, slug string) uuid.UUID {
	t.Helper()
	org, err := s.GetOrganizationBySlug(ctx(t), slug)
	if err != nil {
		t.Fatal(err)
	}
	return org.ID
}

func newAuthMuxWithConfig(s *postgres.Store, cfg config.Config) http.Handler {
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8080"
	}
	if cfg.AppEnv == "" {
		cfg.AppEnv = "test"
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}
	if cfg.ShutdownTimeout == 0 {
		cfg.ShutdownTimeout = time.Second
	}
	return httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, s, nil)
}
