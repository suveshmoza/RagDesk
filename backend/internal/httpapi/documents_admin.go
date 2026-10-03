package httpapi

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

const (
	defaultUploadLimit  = 30
	defaultUploadWindow = time.Hour
	defaultListLimit    = 50
	maxListLimit        = 100
)

func handleCreateDocument(cfg config.Config, db *postgres.Store, limiter *loginLimiter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		if limiter != nil && !limiter.Allow(clientIP(r)) {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "too many requests"})
			return
		}
		if db == nil {
			writeInternal(w)
			return
		}

		if err := r.ParseMultipartForm(cfg.HTTP.MaxUploadBytes + (1 << 20)); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
			return
		}
		file, hdr, err := r.FormFile("file")
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
			return
		}
		defer file.Close()

		if hdr.Size > 0 && hdr.Size > cfg.HTTP.MaxUploadBytes {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": "payload too large"})
			return
		}
		if !allowedUpload(hdr.Filename, hdr.Header.Get("Content-Type")) {
			writeJSON(w, http.StatusUnsupportedMediaType, map[string]any{"error": "unsupported media type"})
			return
		}

		limited := io.LimitReader(file, cfg.HTTP.MaxUploadBytes+1)
		raw, err := io.ReadAll(limited)
		if err != nil {
			writeInternal(w)
			return
		}
		if int64(len(raw)) > cfg.HTTP.MaxUploadBytes {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": "payload too large"})
			return
		}
		if len(raw) == 0 || !utf8.Valid(raw) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
			return
		}

		canonical, err := ingestion.CanonicalForHash(raw)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
			return
		}
		hash := ingestion.ContentHash(canonical)
		title := strings.TrimSpace(r.FormValue("title"))
		if title == "" {
			title = strings.TrimSuffix(filepath.Base(hdr.Filename), filepath.Ext(hdr.Filename))
			if title == "" {
				title = "untitled"
			}
		}

		var doc postgres.Document
		var job *jobs.Job
		err = db.InTx(r.Context(), func(tx *postgres.Store) error {
			created, err := tx.CreateDocument(r.Context(), postgres.CreateDocumentParams{
				OrgID:       ac.OrgID,
				SourceType:  "upload",
				Title:       title,
				RawContent:  canonical,
				ContentHash: hash,
				Status:      "pending",
				Version:     1,
			})
			if err != nil {
				return err
			}
			doc = created
			svc := jobs.NewService(tx)
			job, err = svc.Enqueue(r.Context(), ac.OrgID, doc.ID, "index")
			return err
		})
		if err != nil {
			if errors.Is(err, store.ErrConflict) {
				existing, lookupErr := db.GetDocumentByContentHash(r.Context(), ac.OrgID, hash)
				if lookupErr != nil {
					writeInternal(w)
					return
				}
				writeJSON(w, http.StatusConflict, map[string]any{
					"error":       "conflict",
					"document_id": existing.ID,
				})
				return
			}
			writeInternal(w)
			return
		}

		writeJSON(w, http.StatusAccepted, map[string]any{
			"document_id": doc.ID,
			"job_id":      job.ID,
			"status":      doc.Status,
		})
	})
}

func handleListDocuments(db *postgres.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		if db == nil {
			writeInternal(w)
			return
		}

		var statusFilter *string
		if s := strings.TrimSpace(r.URL.Query().Get("status")); s != "" {
			if !validDocumentStatus(s) {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
				return
			}
			statusFilter = &s
		}

		limit := defaultListLimit
		if raw := r.URL.Query().Get("limit"); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil || n <= 0 || n > maxListLimit {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
				return
			}
			limit = n
		}

		var before *time.Time
		if raw := strings.TrimSpace(r.URL.Query().Get("cursor")); raw != "" {
			t, err := time.Parse(time.RFC3339Nano, raw)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
				return
			}
			before = &t
		}

		docs, err := db.ListDocumentsFiltered(r.Context(), ac.OrgID, statusFilter, before, int32(limit))
		if err != nil {
			writeInternal(w)
			return
		}

		items := make([]map[string]any, 0, len(docs))
		var nextCursor string
		for _, d := range docs {
			items = append(items, publicDocument(d, false))
			nextCursor = d.CreatedAt.UTC().Format(time.RFC3339Nano)
		}
		body := map[string]any{"documents": items}
		if len(docs) == limit && nextCursor != "" {
			body["next_cursor"] = nextCursor
		}
		writeJSON(w, http.StatusOK, body)
	})
}

func handleDeleteDocument(db *postgres.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
			return
		}
		if db == nil {
			writeInternal(w)
			return
		}

		var jobID uuid.UUID
		err = db.InTx(r.Context(), func(tx *postgres.Store) error {
			doc, err := tx.GetDocument(r.Context(), ac.OrgID, id)
			if err != nil {
				return err
			}
			svc := jobs.NewService(tx)
			if doc.Status == "deleting" {
				active, err := svc.CountActive(r.Context(), ac.OrgID, id, "delete")
				if err != nil {
					return err
				}
				if active > 0 {
					if latest, err := svc.LatestForDocument(r.Context(), ac.OrgID, id); err == nil && latest.Operation == "delete" {
						jobID = latest.ID
					}
					return nil
				}
				job, err := svc.Enqueue(r.Context(), ac.OrgID, id, "delete")
				if err != nil {
					return err
				}
				jobID = job.ID
				return nil
			}
			if err := tx.UpdateDocumentStatus(r.Context(), ac.OrgID, id, "deleting"); err != nil {
				return err
			}
			job, err := svc.Enqueue(r.Context(), ac.OrgID, id, "delete")
			if err != nil {
				return err
			}
			jobID = job.ID
			return nil
		})
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "not found"})
				return
			}
			writeInternal(w)
			return
		}
		body := map[string]any{"document_id": id}
		if jobID != uuid.Nil {
			body["job_id"] = jobID
		}
		writeJSON(w, http.StatusAccepted, body)
	})
}

func handleRetryDocument(db *postgres.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
			return
		}
		if db == nil {
			writeInternal(w)
			return
		}

		var jobID uuid.UUID
		err = db.InTx(r.Context(), func(tx *postgres.Store) error {
			doc, err := tx.GetDocument(r.Context(), ac.OrgID, id)
			if err != nil {
				return err
			}
			if doc.Status == "deleting" {
				return errRetryNotAllowed
			}
			svc := jobs.NewService(tx)
			allowed := doc.Status == "failed"
			if !allowed {
				latest, err := svc.LatestForDocument(r.Context(), ac.OrgID, id)
				if err == nil && latest.Status == jobs.StatusDead {
					allowed = true
				} else if err != nil && !errors.Is(err, store.ErrNotFound) {
					return err
				}
			}
			if !allowed {
				return errRetryNotAllowed
			}
			if err := tx.UpdateDocumentStatus(r.Context(), ac.OrgID, id, "pending"); err != nil {
				return err
			}
			job, err := svc.Enqueue(r.Context(), ac.OrgID, id, "index")
			if err != nil {
				return err
			}
			jobID = job.ID
			return nil
		})
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "not found"})
				return
			}
			if errors.Is(err, errRetryNotAllowed) {
				writeJSON(w, http.StatusConflict, map[string]any{"error": "conflict"})
				return
			}
			writeInternal(w)
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{
			"document_id": id,
			"job_id":      jobID,
			"status":      "pending",
		})
	})
}

var errRetryNotAllowed = errors.New("retry not allowed")

func allowedUpload(filename, contentType string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".md", ".markdown", ".txt":
		// ok
	default:
		return false
	}
	ct := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	if ct == "" || ct == "application/octet-stream" {
		return true
	}
	switch ct {
	case "text/plain", "text/markdown", "text/x-markdown":
		return true
	default:
		return false
	}
}

func validDocumentStatus(s string) bool {
	switch s {
	case "pending", "indexing", "ready", "failed", "deleting":
		return true
	default:
		return false
	}
}

func publicDocument(doc postgres.Document, includeContent bool) map[string]any {
	out := map[string]any{
		"id":           doc.ID,
		"org_id":       doc.OrgID,
		"title":        doc.Title,
		"source_type":  doc.SourceType,
		"status":       doc.Status,
		"version":      doc.Version,
		"content_hash": doc.ContentHash,
		"created_at":   doc.CreatedAt.UTC().Format(time.RFC3339Nano),
		"updated_at":   doc.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
	if includeContent {
		out["raw_content"] = doc.RawContent
	}
	return out
}

func adminStack(db *postgres.Store, next http.Handler) http.Handler {
	return Authenticate(db, RequireAuth(RequireRole(auth.RoleAdmin)(next)))
}

func adminMutatingStack(db *postgres.Store, next http.Handler) http.Handler {
	return Authenticate(db, RequireAuth(RequireRole(auth.RoleAdmin)(RequireCSRF(next))))
}
