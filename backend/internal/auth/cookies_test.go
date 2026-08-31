package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
)

func TestSetSessionCookieAttributes(t *testing.T) {
	rec := httptest.NewRecorder()
	expires := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	auth.SetSessionCookie(rec, "sess-token", expires, auth.CookieOptions{Secure: true})

	c := findCookie(t, rec, auth.SessionCookieName)
	if c.Value != "sess-token" {
		t.Fatalf("value = %q", c.Value)
	}
	if !c.HttpOnly {
		t.Fatal("session cookie must be HttpOnly")
	}
	if !c.Secure {
		t.Fatal("session cookie Secure should be true")
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("SameSite = %v, want Lax", c.SameSite)
	}
	if c.Path != "/" {
		t.Fatalf("Path = %q", c.Path)
	}
	if !c.Expires.Equal(expires) {
		t.Fatalf("Expires = %v, want %v", c.Expires, expires)
	}
}

func TestClearSessionCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	auth.ClearSessionCookie(rec, auth.CookieOptions{Secure: false})

	c := findCookie(t, rec, auth.SessionCookieName)
	if c.MaxAge != -1 {
		t.Fatalf("MaxAge = %d, want -1", c.MaxAge)
	}
	if c.Value != "" {
		t.Fatalf("value = %q, want empty", c.Value)
	}
}

func TestSetCSRFCookieNotHttpOnly(t *testing.T) {
	rec := httptest.NewRecorder()
	expires := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	auth.SetCSRFCookie(rec, "csrf-token", expires, auth.CookieOptions{Secure: false})

	c := findCookie(t, rec, auth.CSRFCookieName)
	if c.HttpOnly {
		t.Fatal("CSRF cookie must not be HttpOnly")
	}
	if c.Value != "csrf-token" {
		t.Fatalf("value = %q", c.Value)
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("SameSite = %v, want Lax", c.SameSite)
	}
}

func TestClearCSRFCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	auth.ClearCSRFCookie(rec, auth.CookieOptions{Secure: true})

	c := findCookie(t, rec, auth.CSRFCookieName)
	if c.MaxAge != -1 {
		t.Fatalf("MaxAge = %d, want -1", c.MaxAge)
	}
}

func findCookie(t *testing.T, rec *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("cookie %q not found", name)
	return nil
}
