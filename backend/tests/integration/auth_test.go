//go:build integration

package integration

import (
	"bytes"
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
	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestLoginSuccessSetsCookiesAndMe(t *testing.T) {
	s := openStore(t)
	slug := "login-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	user := seedOrgAdminWithPassword(t, s, slug, email, password)

	mux := newAuthMux(s)

	rec := postLogin(t, mux, slug, email, password)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d body=%s", rec.Code, rec.Body.String())
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["password_hash"]; ok {
		t.Fatal("login must not return password_hash")
	}
	u, _ := body["user"].(map[string]any)
	if u == nil {
		t.Fatalf("missing user: %#v", body)
	}
	if u["email"] != email || u["role"] != "admin" {
		t.Fatalf("user = %#v", u)
	}
	if u["id"] != user.ID.String() || u["org_id"] != user.OrgID.String() {
		t.Fatalf("user ids = %#v", u)
	}

	session := cookieValue(t, rec, auth.SessionCookieName)
	csrf := cookieValue(t, rec, auth.CSRFCookieName)
	if session == "" || csrf == "" {
		t.Fatal("expected session and csrf cookies")
	}

	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	meReq.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: csrf})
	meRec := httptest.NewRecorder()
	mux.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("me status = %d body=%s", meRec.Code, meRec.Body.String())
	}
	var meBody map[string]any
	if err := json.Unmarshal(meRec.Body.Bytes(), &meBody); err != nil {
		t.Fatal(err)
	}
	org, _ := meBody["org"].(map[string]any)
	if org == nil || org["slug"] != slug || org["name"] != slug {
		t.Fatalf("org = %#v", meBody["org"])
	}
}

func TestLoginWrongPasswordAndUnknownEmailAreGeneric401(t *testing.T) {
	s := openStore(t)
	slug := "login-bad-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	seedOrgAdminWithPassword(t, s, slug, email, "integration-login-password")
	mux := newAuthMux(s)

	wrong := postLogin(t, mux, slug, email, "not-the-password")
	unknown := postLogin(t, mux, slug, "nobody@"+slug+".test", "integration-login-password")
	missingOrg := postLogin(t, mux, "no-such-org", email, "integration-login-password")

	for _, rec := range []*httptest.ResponseRecorder{wrong, unknown, missingOrg} {
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401 body=%s", rec.Code, rec.Body.String())
		}
		if rec.Body.String() != wrong.Body.String() {
			t.Fatalf("401 bodies must match: %q vs %q", rec.Body.String(), wrong.Body.String())
		}
		if rec.Header().Get("Set-Cookie") != "" {
			t.Fatal("must not set cookies on failed login")
		}
	}
}

func TestLogoutClearsSessionAndMeUnauthorized(t *testing.T) {
	s := openStore(t)
	slug := "logout-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)
	mux := newAuthMux(s)

	loginRec := postLogin(t, mux, slug, email, password)
	session := cookieValue(t, loginRec, auth.SessionCookieName)
	csrf := cookieValue(t, loginRec, auth.CSRFCookieName)

	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	logoutReq.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: csrf})
	logoutReq.Header.Set(auth.CSRFCookieHeader, csrf)
	logoutRec := httptest.NewRecorder()
	mux.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d body=%s", logoutRec.Code, logoutRec.Body.String())
	}

	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	meRec := httptest.NewRecorder()
	mux.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout status = %d, want 401", meRec.Code)
	}
}

func TestLogoutWithoutCSRFWhenAuthedIsForbidden(t *testing.T) {
	s := openStore(t)
	slug := "logout-csrf-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)
	mux := newAuthMux(s)

	loginRec := postLogin(t, mux, slug, email, password)
	session := cookieValue(t, loginRec, auth.SessionCookieName)
	csrf := cookieValue(t, loginRec, auth.CSRFCookieName)

	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logoutReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	logoutReq.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: csrf})
	// missing X-CSRF-Token header
	logoutRec := httptest.NewRecorder()
	mux.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusForbidden {
		t.Fatalf("logout without CSRF status = %d, want 403", logoutRec.Code)
	}
}

func TestLogoutAnonymousIsIdempotent(t *testing.T) {
	s := openStore(t)
	mux := newAuthMux(s)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}

func TestExpiredSessionMeUnauthorized(t *testing.T) {
	s := openStore(t)
	slug := "expired-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	user := seedOrgAdminWithPassword(t, s, slug, email, password)

	raw, hash, err := auth.NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateSession(ctx(t), user.ID, hash, time.Now().Add(-time.Hour)); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	mux := newAuthMux(s)
	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: raw})
	meRec := httptest.NewRecorder()
	mux.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusUnauthorized {
		t.Fatalf("me status = %d, want 401 body=%s", meRec.Code, meRec.Body.String())
	}
}

func TestMeRefreshesMissingCSRFCookie(t *testing.T) {
	s := openStore(t)
	slug := "csrf-refresh-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)
	mux := newAuthMux(s)

	loginRec := postLogin(t, mux, slug, email, password)
	session := cookieValue(t, loginRec, auth.SessionCookieName)

	meReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	meReq.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: session})
	meRec := httptest.NewRecorder()
	mux.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusOK {
		t.Fatalf("me status = %d body=%s", meRec.Code, meRec.Body.String())
	}
	if cookieValue(t, meRec, auth.CSRFCookieName) == "" {
		t.Fatal("expected CSRF cookie refresh on /me")
	}
}

func seedOrgAdminWithPassword(t *testing.T, s *postgres.Store, slug, email, password string) postgres.User {
	t.Helper()
	c := ctx(t)
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	var user postgres.User
	err = s.InTx(c, func(tx *postgres.Store) error {
		org, err := tx.CreateOrganization(c, slug, slug)
		if err != nil {
			return err
		}
		user, err = tx.CreateUser(c, org.ID, email, "admin", &hash)
		return err
	})
	if err != nil {
		t.Fatalf("seed org+admin: %v", err)
	}
	return user
}

func newAuthMux(s *postgres.Store) http.Handler {
	cfg := config.Config{
		AppEnv:   "test",
		LogLevel: "info",
		Shutdown: time.Second,
		HTTP:     config.HTTP{Addr: ":8080", MaxUploadBytes: 2 * 1024 * 1024},
	}
	return httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, s, nil)
}

func postLogin(t *testing.T, mux http.Handler, orgSlug, email, password string) *httptest.ResponseRecorder {
	t.Helper()
	payload, err := json.Marshal(map[string]string{
		"org_slug": orgSlug,
		"email":    email,
		"password": password,
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func cookieValue(t *testing.T, rec *httptest.ResponseRecorder, name string) string {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

func TestLoginNormalizesSlugAndEmail(t *testing.T) {
	s := openStore(t)
	slug := "login-norm-" + uuid.NewString()[:8]
	email := "admin@" + slug + ".test"
	password := "integration-login-password"
	seedOrgAdminWithPassword(t, s, slug, email, password)
	mux := newAuthMux(s)

	rec := postLogin(t, mux, "  "+strings.ToUpper(slug)+"  ", "  "+strings.ToUpper(email)+"  ", password)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d body=%s", rec.Code, rec.Body.String())
	}
}
