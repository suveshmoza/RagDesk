package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestExtractCitationIDs(t *testing.T) {
	id1 := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	id2 := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	text := "See [cite:" + id1.String() + "] and again [cite:" + id1.String() + "] then [cite:" + id2.String() + "] bad [cite:not-a-uuid]."
	got := extractCitationIDs(text)
	if len(got) != 2 || got[0] != id1 || got[1] != id2 {
		t.Fatalf("got %v", got)
	}
}

func TestSSEWriterSequence(t *testing.T) {
	rec := httptest.NewRecorder()
	w, err := newSSEWriter(rec)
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
