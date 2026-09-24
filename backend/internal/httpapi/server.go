package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

type ctxKey string

const requestIDKey ctxKey = "request_id"

// DBChecker verifies database readiness without exposing connection details.
type DBChecker func(ctx context.Context) error

// NewMux builds the HTTP handler tree for the API process.
// pipeline may be nil; POST /api/v1/queries then returns 503.
func NewMux(cfg config.Config, log *slog.Logger, checkDB DBChecker, db *postgres.Store, pipeline *QueryPipeline) http.Handler {
	loginLimiter := newLoginLimiter(defaultLoginLimit, defaultLoginWindow)
	uploadLimiter := newLoginLimiter(defaultUploadLimit, defaultUploadWindow)
	queryLimiter := newLoginLimiter(defaultQueryLimit, defaultQueryWindow)
	feedbackLimiter := newLoginLimiter(defaultFeedbackLimit, defaultFeedbackWindow)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", handleLive)
	mux.HandleFunc("GET /health/ready", handleReady(cfg, checkDB))
	mux.Handle("POST /api/v1/auth/login", handleLogin(cfg, db, loginLimiter))
	mux.Handle("GET /api/v1/auth/me", Authenticate(db, RequireAuth(handleMe(cfg))))
	mux.Handle("POST /api/v1/auth/logout", Authenticate(db, requireCSRFWhenAuthed(handleLogout(cfg, db))))
	mux.Handle("GET /api/v1/admin/ping", Authenticate(db, RequireAuth(RequireRole(auth.RoleAdmin)(handleAdminPing()))))
	mux.Handle("GET /api/v1/documents/{id}", Authenticate(db, RequireAuth(handleGetDocument(db))))
	mux.Handle("POST /api/v1/admin/documents", adminMutatingStack(db, handleCreateDocument(cfg, db, uploadLimiter)))
	mux.Handle("GET /api/v1/admin/documents", adminStack(db, handleListDocuments(db)))
	mux.Handle("DELETE /api/v1/admin/documents/{id}", adminMutatingStack(db, handleDeleteDocument(db)))
	mux.Handle("POST /api/v1/admin/documents/{id}/retry", adminMutatingStack(db, handleRetryDocument(db)))
	mux.Handle("POST /api/v1/queries", authMutatingStack(db, handleCreateQuery(cfg, log, db, pipeline, queryLimiter)))
	mux.Handle("PUT /api/v1/queries/{id}/feedback", authMutatingStack(db, handleUpsertFeedback(db, feedbackLimiter)))
	mux.Handle("GET /api/v1/dashboard/summary", authStack(db, handleDashboardSummary(cfg, db)))
	mux.Handle("GET /api/v1/dashboard/feedback-series", authStack(db, handleDashboardFeedbackSeries(cfg, db)))
	mux.Handle("GET /api/v1/dashboard/knowledge-gaps", authStack(db, handleDashboardKnowledgeGaps(cfg, db)))
	return requestIDMiddleware(log, mux)
}

func handleLive(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
	})
}

func handleReady(cfg config.Config, checkDB DBChecker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		checks := map[string]any{
			"config": "ok",
		}
		ready := true

		needDB := cfg.ReadyRequireDB || cfg.VectorProvider == config.VectorPGVector || strings.TrimSpace(cfg.DatabaseURL) != ""
		if needDB {
			if strings.TrimSpace(cfg.DatabaseURL) == "" {
				checks["database"] = "missing_config"
				ready = false
			} else if checkDB == nil {
				checks["database"] = "checker_unavailable"
				ready = false
			} else {
				ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
				defer cancel()
				if err := checkDB(ctx); err != nil {
					checks["database"] = "unavailable"
					ready = false
				} else {
					checks["database"] = "ok"
				}
			}
		} else {
			checks["database"] = "skipped"
		}

		status := http.StatusOK
		body := map[string]any{
			"status": "ready",
			"checks": checks,
		}
		if !ready {
			status = http.StatusServiceUnavailable
			body["status"] = "not_ready"
		}
		writeJSON(w, status, body)
	}
}

func requestIDMiddleware(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = newRequestID()
		}
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		start := time.Now()
		next.ServeHTTP(w, r.WithContext(ctx))
		log.Info("request",
			"request_id", id,
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func RequestIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return hex.EncodeToString([]byte(time.Now().Format("150405.000000000")))
	}
	return hex.EncodeToString(b[:])
}
