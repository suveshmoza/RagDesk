package document

import (
	"encoding/json"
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
)

type DocumentHandler struct {
	service        *Service
	maxUploadBytes int64
}

func NewDocumentHandler(service *Service, maxUploadBytes int64) *DocumentHandler {
	return &DocumentHandler{service: service, maxUploadBytes: maxUploadBytes}
}

// GET /api/v1/documents/{id}
func (h *DocumentHandler) GetDocument(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}

	doc, err := h.service.GetDocumentByID(r.Context(), authCtx.OrgID, id)
	if err != nil {
		if errors.Is(err, ErrDocumentNotFound) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	includeContent := r.URL.Query().Get("include_content") == "1"
	if includeContent && authCtx.Role != auth.RoleAdmin {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	writeJSON(w, http.StatusOK, publicDocument(doc, includeContent))
}

// POST /api/v1/admin/documents
func (h *DocumentHandler) CreateDocument(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := r.ParseMultipartForm(h.maxUploadBytes + (1 << 20)); err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}
	defer file.Close()

	if hdr.Size > 0 && hdr.Size > h.maxUploadBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "payload too large")
		return
	}
	if !allowedUpload(hdr.Filename, hdr.Header.Get("Content-Type")) {
		writeError(w, http.StatusUnsupportedMediaType, "unsupported media type")
		return
	}

	limited := io.LimitReader(file, h.maxUploadBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if int64(len(raw)) > h.maxUploadBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "payload too large")
		return
	}
	if len(raw) == 0 || !utf8.Valid(raw) {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}

	canonical, err := ingestion.CanonicalForHash(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(hdr.Filename), filepath.Ext(hdr.Filename))
		if title == "" {
			title = "untitled"
		}
	}

	result, err := h.service.CreateDocument(r.Context(), authCtx.OrgID, title, canonical)
	if err != nil {
		if dup, ok := errors.AsType[*DuplicateError](err); ok {
			writeJSON(w, http.StatusConflict, errorResponse{
				Error:      "conflict",
				DocumentID: &dup.DocumentID,
			})
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusAccepted, acceptedDocumentResponse{
		DocumentID: result.Document.ID,
		JobID:      result.JobID,
		Status:     string(result.Document.Status),
	})
}

var errBadListQuery = errors.New("bad list query")

// GET /api/v1/admin/documents
func (h *DocumentHandler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	filter, err := listFilterFromQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}

	docs, err := h.service.ListDocuments(r.Context(), authCtx.OrgID, filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	items := make([]documentResponse, 0, len(docs))
	var nextCursor string
	for _, doc := range docs {
		items = append(items, publicDocument(doc, false))
		nextCursor = doc.CreatedAt.UTC().Format(time.RFC3339Nano)
	}
	body := documentListResponse{Documents: items}
	if len(docs) == filter.Limit && nextCursor != "" {
		body.NextCursor = nextCursor
	}
	writeJSON(w, http.StatusOK, body)
}

func listFilterFromQuery(r *http.Request) (ListFilter, error) {
	query := r.URL.Query()
	filter := ListFilter{Limit: DefaultListLimit}

	if status := strings.TrimSpace(query.Get("status")); status != "" {
		if !ValidStatus(status) {
			return ListFilter{}, errBadListQuery
		}
		filter.Status = status
	}

	if raw := query.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 || n > MaxListLimit {
			return ListFilter{}, errBadListQuery
		}
		filter.Limit = n
	}

	if raw := strings.TrimSpace(query.Get("cursor")); raw != "" {
		createdBefore, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			return ListFilter{}, errBadListQuery
		}
		filter.CreatedBefore = &createdBefore
	}
	return filter, nil
}

// DELETE /api/v1/admin/documents/{id}
func (h *DocumentHandler) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}

	result, err := h.service.DeleteDocument(r.Context(), authCtx.OrgID, id)
	if err != nil {
		if errors.Is(err, ErrDocumentNotFound) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	body := deleteDocumentResponse{DocumentID: result.DocumentID}
	if result.JobID != uuid.Nil {
		body.JobID = &result.JobID
	}
	writeJSON(w, http.StatusAccepted, body)
}

// POST /api/v1/admin/documents/{id}/retry
func (h *DocumentHandler) RetryDocument(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}

	result, err := h.service.RetryDocument(r.Context(), authCtx.OrgID, id)
	if err != nil {
		if errors.Is(err, ErrDocumentNotFound) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		if errors.Is(err, ErrRetryNotAllowed) {
			writeError(w, http.StatusConflict, "conflict")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusAccepted, acceptedDocumentResponse{
		DocumentID: result.Document.ID,
		JobID:      result.JobID,
		Status:     string(result.Document.Status),
	})
}

func allowedUpload(filename, contentType string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".md", ".markdown", ".txt":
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

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
