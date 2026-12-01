package sse

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSSEWriterSequence(t *testing.T) {
	rec := httptest.NewRecorder()
	w, err := NewSSEWriter(rec)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Event("meta", map[string]any{"query_id": "x"}); err != nil {
		t.Fatal(err)
	}
	if err := w.Event("token", map[string]any{"text": "hi"}); err != nil {
		t.Fatal(err)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "event: meta") || !strings.Contains(body, `"seq":1`) {
		t.Fatalf("meta missing: %s", body)
	}
	if !strings.Contains(body, "event: token") || !strings.Contains(body, `"seq":2`) {
		t.Fatalf("token missing: %s", body)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("content-type=%q", ct)
	}
}

func TestSSEWriterRequiresFlusher(t *testing.T) {
	w := &nonFlusher{header: make(http.Header)}
	_, err := NewSSEWriter(w)
	if err == nil {
		t.Fatal("expected error without Flusher")
	}
}

type nonFlusher struct {
	header http.Header
	code   int
}

func (n *nonFlusher) Header() http.Header         { return n.header }
func (n *nonFlusher) Write(b []byte) (int, error) { return len(b), nil }
func (n *nonFlusher) WriteHeader(status int)      { n.code = status }

func TestSSEWriterHeartbeatDoesNotAdvanceSeq(t *testing.T) {
	rec := httptest.NewRecorder()
	w, err := NewSSEWriter(rec)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Heartbeat(); err != nil {
		t.Fatal(err)
	}
	if err := w.Event("meta", nil); err != nil {
		t.Fatal(err)
	}
	body := rec.Body.String()
	if !strings.Contains(body, ": keepalive\n\n") {
		t.Fatalf("heartbeat missing: %q", body)
	}
	if !strings.Contains(body, `"seq":1`) {
		t.Fatalf("seq advanced by heartbeat: %q", body)
	}
}

func TestSSEWriterStartHeartbeat(t *testing.T) {
	rec := httptest.NewRecorder()
	w, err := NewSSEWriter(rec)
	if err != nil {
		t.Fatal(err)
	}
	stop := w.StartHeartbeat(context.Background(), 5*time.Millisecond)
	time.Sleep(40 * time.Millisecond)
	stop()
	stop() // idempotent
	if n := strings.Count(rec.Body.String(), ": keepalive"); n < 2 {
		t.Fatalf("heartbeats=%d", n)
	}
	before := rec.Body.Len()
	time.Sleep(20 * time.Millisecond)
	if rec.Body.Len() != before {
		t.Fatal("heartbeat kept running after stop")
	}
}

func TestSSEWriterConcurrentEventsAndHeartbeat(t *testing.T) {
	rec := httptest.NewRecorder()
	w, err := NewSSEWriter(rec)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); _ = w.Event("token", map[string]any{"text": "x"}) }()
		go func() { defer wg.Done(); _ = w.Heartbeat() }()
	}
	wg.Wait()
	if n := strings.Count(rec.Body.String(), "event: token"); n != 20 {
		t.Fatalf("events=%d", n)
	}
	if !strings.Contains(rec.Body.String(), `"seq":20`) {
		t.Fatal("seq 20 missing")
	}
}
