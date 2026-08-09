package httpapi_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/config"
	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
)

func TestHealthLive(t *testing.T) {
	cfg := config.Config{HTTPAddr: ":8080", AppEnv: "test", LogLevel: "info", ShutdownTimeout: time.Second}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Fatal("expected X-Request-ID header")
	}
}

func TestHealthReadySkippedDB(t *testing.T) {
	cfg := config.Config{ReadyRequireDB: false, AppEnv: "test", LogLevel: "info", ShutdownTimeout: time.Second}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ready" {
		t.Fatalf("body status = %#v", body["status"])
	}
}
