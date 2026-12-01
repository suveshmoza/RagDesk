package httpapi_test

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
)

func TestLoginMalformedBody(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTP{Addr: ":8080"}, AppEnv: "test", LogLevel: "info", Shutdown: time.Second}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil)

	cases := []struct {
		name string
		body string
	}{
		{name: "invalid json", body: `{`},
		{name: "empty object", body: `{}`},
		{name: "missing password", body: `{"org_slug":"local","email":"admin@local.test"}`},
		{name: "blank fields", body: `{"org_slug":"  ","email":"  ","password":""}`},
		{name: "array", body: `[]`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["error"] != "malformed request" {
				t.Fatalf("error = %#v", body["error"])
			}
			if rec.Header().Get("Set-Cookie") != "" {
				t.Fatal("must not set cookies on malformed login")
			}
		})
	}
}

func TestLoginDoesNotTreatMalformedAsUnauthorized(t *testing.T) {
	cfg := config.Config{HTTP: config.HTTP{Addr: ":8080"}, AppEnv: "test", LogLevel: "info", Shutdown: time.Second}
	mux := httpapi.NewMux(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil, nil, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader([]byte(`not json`)))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code == http.StatusUnauthorized {
		t.Fatal("malformed body must be 400, not 401")
	}
}
