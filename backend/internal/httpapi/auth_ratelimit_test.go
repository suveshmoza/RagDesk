package httpapi

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLoginLimiterWindow(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	l := newLoginLimiter(3, time.Minute)
	l.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if !l.Allow("1.2.3.4") {
			t.Fatalf("attempt %d should be allowed", i+1)
		}
	}
	if l.Allow("1.2.3.4") {
		t.Fatal("4th attempt should be blocked")
	}
	if !l.Allow("9.9.9.9") {
		t.Fatal("other IP should not share the bucket")
	}

	now = now.Add(time.Minute + time.Second)
	if !l.Allow("1.2.3.4") {
		t.Fatal("attempt after window should be allowed")
	}
}

func TestLoginRateLimitReturns429(t *testing.T) {
	limiter := newLoginLimiter(2, time.Minute)
	h := rateLimitByIP(limiter, nil, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
		req.RemoteAddr = "10.0.0.1:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code == http.StatusTooManyRequests {
			t.Fatalf("attempt %d should not be rate limited yet", i+1)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
	req.RemoteAddr = "10.0.0.1:1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["error"] != "too many requests" {
		t.Fatalf("error = %#v", resp["error"])
	}
}

func TestClientIPIgnoresXFFWithoutTrustedProxy(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.1, 10.0.0.1")
	req.RemoteAddr = "127.0.0.1:9"
	if got := clientIP(req, nil); got != "127.0.0.1" {
		t.Fatalf("clientIP = %q, want remote addr when proxies untrusted", got)
	}
}

func TestClientIPFromXForwardedForWhenTrusted(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.1, 10.0.0.1")
	req.RemoteAddr = "10.0.0.5:9"
	trusted := parseTrustedProxies([]string{"10.0.0.0/8"})
	if got := clientIP(req, trusted); got != "203.0.113.1" {
		t.Fatalf("clientIP = %q", got)
	}
}

func TestLoginLimiterSweepRemovesStaleKeys(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	l := newLoginLimiter(3, time.Minute)
	l.now = func() time.Time { return now }
	if !l.Allow("stale") {
		t.Fatal("allow")
	}
	now = now.Add(2 * time.Minute)
	l.sweep()
	l.mu.Lock()
	_, ok := l.attempts["stale"]
	l.mu.Unlock()
	if ok {
		t.Fatal("stale key should be swept")
	}
}
