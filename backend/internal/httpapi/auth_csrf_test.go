package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
)

func TestRequireCSRFBlocksBadToken(t *testing.T) {
	called := false
	h := httpapi.RequireCSRF(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: "cookie-token"})
	req.Header.Set(auth.CSRFCookieHeader, "header-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	if called {
		t.Fatal("next handler should not run")
	}
}

func TestRequireCSRFAllowsMatchingToken(t *testing.T) {
	called := false
	h := httpapi.RequireCSRF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))

	token := "matching-csrf-token"
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req.AddCookie(&http.Cookie{Name: auth.CSRFCookieName, Value: token})
	req.Header.Set(auth.CSRFCookieHeader, token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if !called {
		t.Fatal("next handler should run")
	}
}

func TestRequireCSRFSkipsSafeMethods(t *testing.T) {
	called := false
	h := httpapi.RequireCSRF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || !called {
		t.Fatalf("GET should pass through: status=%d called=%v", rec.Code, called)
	}
}

func TestRequireAuthAllowsContextWithOrg(t *testing.T) {
	h := httpapi.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok || ac.OrgSlug != "acme" {
			t.Fatalf("auth context = %#v ok=%v", ac, ok)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(auth.WithContext(req.Context(), auth.Context{
		UserID:  uuid.New(),
		OrgID:   uuid.New(),
		OrgSlug: "acme",
		OrgName: "Acme",
		Role:    "admin",
		Email:   "admin@acme.test",
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}
}
