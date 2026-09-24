package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/config"
)

func TestDashboardRequiresAuth(t *testing.T) {
	cfg := config.Config{
		HTTPAddr: ":8080", AppEnv: "test", LogLevel: "info", ShutdownTimeout: time.Second,
		DashboardMinSample: 10, DashboardMaxRangeDays: 90, DashboardLowAnswerability: 0.35,
	}
	mux := NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil)
	for _, path := range []string{
		"/api/v1/dashboard/summary",
		"/api/v1/dashboard/feedback-series",
		"/api/v1/dashboard/knowledge-gaps",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s status=%d want 401", path, rec.Code)
		}
	}
}
