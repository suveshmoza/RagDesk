//go:build integration

package integration

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestAdminPingRequiresAdminRole(t *testing.T) {
	s := openStore(t)
	slug := "authz-admin-" + uuid.NewString()[:8]
	adminEmail := "admin@" + slug + ".test"
	memberEmail := "member@" + slug + ".test"
	password := "integration-login-password"

	admin := seedOrgAdminWithPassword(t, s, slug, adminEmail, password)
	seedMemberWithPassword(t, s, admin.OrgID, memberEmail, password)
	mux := newAuthMux(s)

	adminSession := loginSession(t, mux, slug, adminEmail, password)
	memberSession := loginSession(t, mux, slug, memberEmail, password)

	adminRec := getWithSession(t, mux, "/api/v1/admin/ping", adminSession)
	if adminRec.Code != http.StatusOK {
		t.Fatalf("admin ping status = %d body=%s", adminRec.Code, adminRec.Body.String())
	}

	memberRec := getWithSession(t, mux, "/api/v1/admin/ping", memberSession)
	if memberRec.Code != http.StatusForbidden {
		t.Fatalf("member ping status = %d, want 403 body=%s", memberRec.Code, memberRec.Body.String())
	}

	memberMe := getWithSession(t, mux, "/api/v1/auth/me", memberSession)
	if memberMe.Code != http.StatusOK {
		t.Fatalf("member me status = %d, want 200", memberMe.Code)
	}

	anon := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ping", nil)
	anonRec := httptest.NewRecorder()
	mux.ServeHTTP(anonRec, anon)
	if anonRec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous ping status = %d, want 401", anonRec.Code)
	}
}

func TestDocumentStubIsOrgScoped(t *testing.T) {
	s := openStore(t)
	c := ctx(t)

	slugA := "doc-a-" + uuid.NewString()[:8]
	slugB := "doc-b-" + uuid.NewString()[:8]
	password := "integration-login-password"
	emailA := "admin@" + slugA + ".test"
	emailB := "admin@" + slugB + ".test"

	userA := seedOrgAdminWithPassword(t, s, slugA, emailA, password)
	seedOrgAdminWithPassword(t, s, slugB, emailB, password)

	docA, err := s.CreateDocument(c, postgres.CreateDocumentParams{
		OrgID:       userA.OrgID,
		SourceType:  "upload",
		Title:       "Org A Doc",
		RawContent:  "# hello",
		ContentHash: "hash-" + uuid.NewString(),
		Status:      "ready",
		Version:     1,
	})
	if err != nil {
		t.Fatalf("CreateDocument: %v", err)
	}

	mux := newAuthMux(s)
	sessionA := loginSession(t, mux, slugA, emailA, password)
	sessionB := loginSession(t, mux, slugB, emailB, password)

	own := getWithSession(t, mux, "/api/v1/documents/"+docA.ID.String(), sessionA)
	if own.Code != http.StatusOK {
		t.Fatalf("own org doc status = %d body=%s", own.Code, own.Body.String())
	}

	cross := getWithSession(t, mux, "/api/v1/documents/"+docA.ID.String(), sessionB)
	if cross.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant status = %d, want 404 body=%s", cross.Code, cross.Body.String())
	}
}

func TestDocumentStubIgnoresClientOrgID(t *testing.T) {
	s := openStore(t)
	c := ctx(t)

	slugA := "ignore-a-" + uuid.NewString()[:8]
	slugB := "ignore-b-" + uuid.NewString()[:8]
	password := "integration-login-password"
	emailA := "admin@" + slugA + ".test"
	emailB := "admin@" + slugB + ".test"

	userA := seedOrgAdminWithPassword(t, s, slugA, emailA, password)
	userB := seedOrgAdminWithPassword(t, s, slugB, emailB, password)

	docA, err := s.CreateDocument(c, postgres.CreateDocumentParams{
		OrgID:       userA.OrgID,
		SourceType:  "upload",
		Title:       "Secret A",
		RawContent:  "secret",
		ContentHash: "hash-" + uuid.NewString(),
		Status:      "ready",
		Version:     1,
	})
	if err != nil {
		t.Fatalf("CreateDocument: %v", err)
	}

	mux := newAuthMux(s)
	sessionB := loginSession(t, mux, slugB, emailB, password)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/documents/"+docA.ID.String()+"?org_id="+userA.OrgID.String(), nil)
	req.Header.Set("X-Org-ID", userA.OrgID.String())
	req.Header.Set("Org-ID", userB.OrgID.String())
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: sessionB})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 when client supplies foreign org_id body=%s", rec.Code, rec.Body.String())
	}
}

func seedMemberWithPassword(t *testing.T, s *postgres.Store, orgID uuid.UUID, email, password string) postgres.User {
	t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	user, err := s.CreateUser(ctx(t), orgID, email, auth.RoleMember, &hash)
	if err != nil {
		t.Fatalf("CreateUser member: %v", err)
	}
	return user
}

func loginSession(t *testing.T, mux http.Handler, orgSlug, email, password string) string {
	t.Helper()
	rec := postLogin(t, mux, orgSlug, email, password)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d body=%s", rec.Code, rec.Body.String())
	}
	session := cookieValue(t, rec, auth.SessionCookieName)
	if session == "" {
		t.Fatal("missing session cookie")
	}
	return session
}

func getWithSession(t *testing.T, mux http.Handler, path, session string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}
