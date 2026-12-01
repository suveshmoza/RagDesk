package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/httpx"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// DBChecker verifies database readiness without exposing connection details.
type DBChecker func(ctx context.Context) error

// NewMux builds the HTTP handler tree for the API process.
// db must be non-nil. pipeline may be nil; POST /api/v1/queries then returns 503.
func NewMux(cfg config.Config, log *slog.Logger, checkDB DBChecker, db *postgres.Store, pipeline *QueryPipeline) http.Handler {
	if db == nil {
		return NewMuxWithoutDB(cfg, log, checkDB)
	}
	return buildMux(cfg, log, checkDB, newRouteHandlers(cfg, log, db, pipeline))
}

// NewMuxWithoutDB builds auth-wall routes for unit tests that do not need a store.
// Handlers fail closed (401/503) because services are nil.
func NewMuxWithoutDB(cfg config.Config, log *slog.Logger, checkDB DBChecker) http.Handler {
	return buildMux(cfg, log, checkDB, newStubRouteHandlers(cfg))
}

func buildMux(cfg config.Config, log *slog.Logger, checkDB DBChecker, h routeHandlers) http.Handler {
	loginLimiter := newLoginLimiter(defaultLoginLimit, defaultLoginWindow)
	uploadLimiter := newLoginLimiter(defaultUploadLimit, defaultUploadWindow)
	queryLimiter := newLoginLimiter(defaultQueryLimit, defaultQueryWindow)
	feedbackLimiter := newLoginLimiter(defaultFeedbackLimit, defaultFeedbackWindow)
	trustedProxies := parseTrustedProxies(cfg.HTTP.TrustedProxies)

	var sessions SessionResolver
	if h.sessions != nil {
		sessions = h.sessions
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", handleLive)
	mux.HandleFunc("GET /health/ready", handleReady(cfg, checkDB))
	mux.Handle("POST /api/v1/auth/login", rateLimitByIP(loginLimiter, trustedProxies, httpx.Serve(h.auth.Login)))
	mux.Handle("GET /api/v1/auth/me", Authenticate(sessions, RequireAuth(httpx.Serve(h.auth.Me))))
	mux.Handle("POST /api/v1/auth/logout", Authenticate(sessions, requireCSRFWhenAuthed(httpx.Serve(h.auth.Logout))))
	mux.Handle("GET /api/v1/admin/ping", Authenticate(sessions, RequireAuth(RequireRole(auth.RoleAdmin)(handleAdminPing()))))
	mux.Handle("GET /api/v1/documents/{id}", Authenticate(sessions, RequireAuth(httpx.Serve(h.document.GetDocument))))
	mux.Handle("POST /api/v1/admin/documents", adminMutatingStack(sessions, rateLimitByIP(uploadLimiter, trustedProxies, httpx.Serve(h.document.CreateDocument))))
	mux.Handle("GET /api/v1/admin/documents", adminStack(sessions, httpx.Serve(h.document.ListDocuments)))
	mux.Handle("DELETE /api/v1/admin/documents/{id}", adminMutatingStack(sessions, httpx.Serve(h.document.DeleteDocument)))
	mux.Handle("POST /api/v1/admin/documents/{id}/retry", adminMutatingStack(sessions, httpx.Serve(h.document.RetryDocument)))
	mux.Handle("GET /api/v1/admin/embed-tokens", adminStack(sessions, httpx.Serve(h.embed.List)))
	mux.Handle("POST /api/v1/admin/embed-tokens", adminMutatingStack(sessions, httpx.Serve(h.embed.Create)))
	mux.Handle("DELETE /api/v1/admin/embed-tokens/{id}", adminMutatingStack(sessions, httpx.Serve(h.embed.Revoke)))
	mux.Handle("POST /api/v1/queries", authMutatingStack(sessions, rateLimitByUser(queryLimiter, httpx.Serve(h.query.CreateQuery))))
	mux.Handle("POST /api/v1/public/queries", rateLimitByIP(queryLimiter, trustedProxies, httpx.Serve(h.embedPublic.CreateQuery)))
	mux.Handle("PUT /api/v1/queries/{id}/feedback", authMutatingStack(sessions, rateLimitByUser(feedbackLimiter, httpx.Serve(h.feedback.UpsertFeedback))))
	mux.Handle("GET /api/v1/dashboard/summary", authStack(sessions, httpx.Serve(h.dashboard.Summary)))
	mux.Handle("GET /api/v1/dashboard/feedback-series", authStack(sessions, httpx.Serve(h.dashboard.FeedbackSeries)))
	mux.Handle("GET /api/v1/dashboard/knowledge-gaps", authStack(sessions, httpx.Serve(h.dashboard.KnowledgeGaps)))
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

		needDB := cfg.Provider.Vector.Name == config.VectorPGVector || strings.TrimSpace(cfg.Database.URL) != ""
		if needDB {
			if strings.TrimSpace(cfg.Database.URL) == "" {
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
		if !requestIDPattern.MatchString(id) {
			id = newRequestID()
		}
		w.Header().Set("X-Request-ID", id)
		ctx := observability.WithRequestID(r.Context(), id)
		ctx, span := observability.Start(ctx, "http.request",
			semconv.HTTPRequestMethodKey.String(r.Method),
		)
		sw := &statusWriter{ResponseWriter: w}
		start := time.Now()
		// ServeMux writes Pattern on the request it receives. WithContext
		// returns a copy, so the route has to be read from that copy.
		req := r.WithContext(ctx)
		defer func() {
			route := req.Pattern
			if route == "" {
				route = "unmatched"
			}
			status := sw.status
			if status == 0 {
				status = http.StatusOK
			}
			// ServeMux Pattern already starts with the method ("GET /health/live").
			spanName := route
			if route == "unmatched" {
				spanName = req.Method + " unmatched"
			}
			span.SetName(spanName)
			span.SetAttributes(
				semconv.HTTPRoute(route),
				semconv.HTTPResponseStatusCode(status),
			)
			if status >= 500 {
				span.SetStatus(codes.Error, "error")
			}
			span.End()
			observability.DefaultMetrics.ObserveHTTP(req.Method, route, status, time.Since(start))
			if log != nil {
				log.InfoContext(ctx, "request",
					"request_id", id,
					"method", req.Method,
					"route", route,
					"status", status,
					"duration_ms", time.Since(start).Milliseconds(),
				)
			}
		}()
		next.ServeHTTP(sw, req)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusWriter) WriteHeader(code int) {
	if !w.wrote {
		w.status = code
		w.wrote = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.status = http.StatusOK
		w.wrote = true
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func RequestIDFromContext(ctx context.Context) string {
	return observability.RequestIDFromContext(ctx)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.MarshalWrite(w, body)
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return hex.EncodeToString([]byte(time.Now().Format("150405.000000000")))
	}
	return hex.EncodeToString(b[:])
}
