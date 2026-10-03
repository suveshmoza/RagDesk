package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	dto "github.com/prometheus/client_model/go"
	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
)

func TestHealthLive(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTP{Addr: ":8080"}, AppEnv: "test", LogLevel: "info", Shutdown: time.Second}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil)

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
	cfg := config.Config{
		Provider: config.Provider{Vector: config.Vector{Name: "qdrant", QdrantURL: "http://localhost:6333"}},
		AppEnv:   "test",
		LogLevel: "info",
		Shutdown: time.Second,
	}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil)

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

func TestHealthReadyDBFailure(t *testing.T) {
	cfg := config.Config{
		Database: config.Database{URL: "postgres://x"},
		Provider: config.Provider{Vector: config.Vector{Name: config.VectorPGVector}},
		AppEnv:   "test",
		LogLevel: "info",
		Shutdown: time.Second,
	}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), func(ctx context.Context) error {
		return errors.New("down")
	}, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestRequestMetricUsesMatchedRoute(t *testing.T) {
	matched, err := observability.DefaultMetrics.HTTPRequests.GetMetricWithLabelValues(http.MethodGet, "GET /health/live", "200")
	if err != nil {
		t.Fatal(err)
	}
	missed, err := observability.DefaultMetrics.HTTPRequests.GetMetricWithLabelValues(http.MethodGet, "unmatched", "404")
	if err != nil {
		t.Fatal(err)
	}
	matchedBefore := counterValue(t, matched)
	missedBefore := counterValue(t, missed)

	cfg := config.Config{HTTP: config.HTTP{Addr: ":8080"}, AppEnv: "test", LogLevel: "info", Shutdown: time.Second}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil)

	live := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	liveRec := httptest.NewRecorder()
	mux.ServeHTTP(liveRec, live)
	if liveRec.Code != http.StatusOK {
		t.Fatalf("live status = %d", liveRec.Code)
	}

	unknown := httptest.NewRequest(http.MethodGet, "/no-such-route", nil)
	unknownRec := httptest.NewRecorder()
	mux.ServeHTTP(unknownRec, unknown)
	if unknownRec.Code != http.StatusNotFound {
		t.Fatalf("unknown status = %d", unknownRec.Code)
	}

	if got := counterValue(t, matched); got != matchedBefore+1 {
		t.Fatalf("matched route counter = %v, want %v", got, matchedBefore+1)
	}
	if got := counterValue(t, missed); got != missedBefore+1 {
		t.Fatalf("unmatched route counter = %v, want %v", got, missedBefore+1)
	}
}

func counterValue(t *testing.T, c interface{ Write(*dto.Metric) error }) float64 {
	t.Helper()
	var m dto.Metric
	if err := c.Write(&m); err != nil {
		t.Fatal(err)
	}
	return m.GetCounter().GetValue()
}
