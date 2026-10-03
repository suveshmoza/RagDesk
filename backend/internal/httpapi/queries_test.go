package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
)

func TestCreateQueryUnauthorizedWithoutSession(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTP{Addr: ":8080"}, AppEnv: "test", LogLevel: "info", Shutdown: time.Second, Retrieval: config.Retrieval{MaxQuestionChars: 4000}}
	mux := NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/queries", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestSSEWriterRequiresFlusher(t *testing.T) {
	w := &nonFlusher{header: make(http.Header)}
	_, err := newSSEWriter(w)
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
