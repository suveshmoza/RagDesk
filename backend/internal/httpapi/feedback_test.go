package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/config"
	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
)

func TestFeedbackUnauthorized(t *testing.T) {
	cfg := config.Config{HTTPAddr: ":8080", AppEnv: "test", LogLevel: "info", ShutdownTimeout: time.Second}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil)
	body, _ := json.Marshal(map[string]any{"rating": 1})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/queries/"+uuid.NewString()+"/feedback", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", rec.Code)
	}
	_ = auth.RoleAdmin
}
