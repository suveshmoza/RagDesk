package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
)

func TestNewSessionTokenUniqueAndHashLength(t *testing.T) {
	raw1, hash1, err := auth.NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken: %v", err)
	}
	raw2, hash2, err := auth.NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken: %v", err)
	}
	if raw1 == raw2 {
		t.Fatal("expected unique session tokens")
	}
	if len(hash1) != 64 || len(hash2) != 64 {
		t.Fatalf("token hash length want 64 hex chars, got %d and %d", len(hash1), len(hash2))
	}
}

func TestHashSessionTokenMatchesNewSessionToken(t *testing.T) {
	raw, hash, err := auth.NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken: %v", err)
	}
	if auth.HashSessionToken(raw) != hash {
		t.Fatal("HashSessionToken should match hash from NewSessionToken")
	}
}

func TestSessionExpiresAddsTTL(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	ttl := 2 * time.Hour
	got := auth.SessionExpires(now, ttl)
	if !got.Equal(now.Add(ttl)) {
		t.Fatalf("SessionExpires = %v, want %v", got, now.Add(ttl))
	}
}

func TestSessionTokenFromRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: "abc123"})

	raw, err := auth.SessionTokenFromRequest(req)
	if err != nil {
		t.Fatalf("SessionTokenFromRequest: %v", err)
	}
	if raw != "abc123" {
		t.Fatalf("token = %q", raw)
	}
}

func TestSessionTokenFromRequestMissing(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	_, err := auth.SessionTokenFromRequest(req)
	if err == nil {
		t.Fatal("expected error when cookie missing")
	}
}

func TestSessionTokenFromRequestEmptyValue(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: ""})

	_, err := auth.SessionTokenFromRequest(req)
	if err == nil {
		t.Fatal("expected error when cookie value empty")
	}
}
