package httpapi_test

import (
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
)

func TestMeUnauthorizedWithoutSession(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTP{Addr: ":8080"}, AppEnv: "test", LogLevel: "info", Shutdown: time.Second}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "unauthorized" {
		t.Fatalf("error = %#v", body["error"])
	}
}

func TestRequireAuthRejectsAnonymous(t *testing.T) {
	called := false
	h := httpapi.RequireAuth(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if called {
		t.Fatal("next handler should not run")
	}
}

func TestRequireAuthAllowsContext(t *testing.T) {
	called := false
	h := httpapi.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			t.Fatal("expected auth context")
		}
		if ac.Email != "admin@acme.test" {
			t.Fatalf("email = %q", ac.Email)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(auth.WithContext(req.Context(), auth.Context{
		UserID: uuid.New(),
		OrgID:  uuid.New(),
		Role:   "admin",
		Email:  "admin@acme.test",
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if !called {
		t.Fatal("next handler should run")
	}
}

func TestRequireRoleRejectsMember(t *testing.T) {
	called := false
	h := httpapi.RequireRole(auth.RoleAdmin)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ping", nil)
	req = req.WithContext(auth.WithContext(req.Context(), auth.Context{
		UserID: uuid.New(),
		OrgID:  uuid.New(),
		Role:   auth.RoleMember,
		Email:  "member@acme.test",
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	if called {
		t.Fatal("next handler should not run")
	}
}

func TestRequireRoleAllowsAdmin(t *testing.T) {
	called := false
	h := httpapi.RequireRole(auth.RoleAdmin)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ping", nil)
	req = req.WithContext(auth.WithContext(req.Context(), auth.Context{
		UserID: uuid.New(),
		OrgID:  uuid.New(),
		Role:   auth.RoleAdmin,
		Email:  "admin@acme.test",
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || !called {
		t.Fatalf("status = %d called=%v", rec.Code, called)
	}
}

func TestRequireRoleUnauthorizedWithoutContext(t *testing.T) {
	h := httpapi.RequireRole(auth.RoleAdmin)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestAuthenticateMissingCookieIsAnonymous(t *testing.T) {
	h := httpapi.Authenticate(nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.ContextFromRequest(r.Context()); ok {
			t.Fatal("anonymous request should have no auth context")
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}
