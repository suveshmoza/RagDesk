package sse

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
