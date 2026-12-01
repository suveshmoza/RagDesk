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
	"github.com/suveshmoza/ragdesk/backend/internal/content"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/httpx"
)

type DocumentHandler struct {
	service        *Service
	maxUploadBytes int64
}

func NewDocumentHandler(service *Service, maxUploadBytes int64) *DocumentHandler {
	return &DocumentHandler{service: service, maxUploadBytes: maxUploadBytes}
}

// GET /api/v1/documents/{id}
func (h *DocumentHandler) GetDocument(w http.ResponseWriter, r *http.Request) error {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		return httpx.ErrUnauthorized
	}

	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httpx.ErrBadJSON
	}

	doc, err := h.service.GetDocumentByID(r.Context(), authCtx.OrgID, id)
	if err != nil {
		return mapDocErr(err)
	}

	includeContent := r.URL.Query().Get("include_content") == "1"
	if includeContent && authCtx.Role != auth.RoleAdmin {
		return &httpx.Error{Status: http.StatusForbidden, Message: "forbidden"}
	}

	return writeJSON(w, http.StatusOK, publicDocument(doc, includeContent))
}

// POST /api/v1/admin/documents
func (h *DocumentHandler) CreateDocument(w http.ResponseWriter, r *http.Request) error {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		return httpx.ErrUnauthorized
	}

	if err := r.ParseMultipartForm(h.maxUploadBytes + (1 << 20)); err != nil {
		return httpx.ErrBadJSON
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		return httpx.ErrBadJSON
	}
	defer file.Close()

	if hdr.Size > 0 && hdr.Size > h.maxUploadBytes {
		return httpx.ErrPayloadTooLarge
	}
	if !allowedUpload(hdr.Filename, hdr.Header.Get("Content-Type")) {
		return &httpx.Error{Status: http.StatusUnsupportedMediaType, Message: "unsupported media type"}
	}

	limited := io.LimitReader(file, h.maxUploadBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return err
	}
	if int64(len(raw)) > h.maxUploadBytes {
		return httpx.ErrPayloadTooLarge
	}
	if len(raw) == 0 || !utf8.Valid(raw) {
		return httpx.ErrBadJSON
	}

	canonical, err := content.CanonicalForHash(raw)
	if err != nil {
		return httpx.ErrBadJSON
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
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			return json.NewEncoder(w).Encode(errorResponse{
				Error:      "conflict",
				DocumentID: &dup.DocumentID,
			})
		}
		return err
	}

	return writeJSON(w, http.StatusAccepted, acceptedDocumentResponse{
		DocumentID: result.Document.ID,
		JobID:      result.JobID,
		Status:     string(result.Document.Status),
	})
}

var errBadListQuery = errors.New("bad list query")

// GET /api/v1/admin/documents
func (h *DocumentHandler) ListDocuments(w http.ResponseWriter, r *http.Request) error {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		return httpx.ErrUnauthorized
	}

	filter, err := listFilterFromQuery(r)
	if err != nil {
		return httpx.ErrBadJSON
	}

	docs, err := h.service.ListDocuments(r.Context(), authCtx.OrgID, filter)
	if err != nil {
		return err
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
	return writeJSON(w, http.StatusOK, body)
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
func (h *DocumentHandler) DeleteDocument(w http.ResponseWriter, r *http.Request) error {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		return httpx.ErrUnauthorized
	}

	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httpx.ErrBadJSON
	}

	result, err := h.service.DeleteDocument(r.Context(), authCtx.OrgID, id)
	if err != nil {
		return mapDocErr(err)
	}

	body := deleteDocumentResponse{DocumentID: result.DocumentID}
	if result.JobID != uuid.Nil {
		body.JobID = &result.JobID
	}
	return writeJSON(w, http.StatusAccepted, body)
}

// POST /api/v1/admin/documents/{id}/retry
func (h *DocumentHandler) RetryDocument(w http.ResponseWriter, r *http.Request) error {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		return httpx.ErrUnauthorized
	}

	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httpx.ErrBadJSON
	}

	result, err := h.service.RetryDocument(r.Context(), authCtx.OrgID, id)
	if err != nil {
		return mapDocErr(err)
	}

	return writeJSON(w, http.StatusAccepted, acceptedDocumentResponse{
		DocumentID: result.Document.ID,
		JobID:      result.JobID,
		Status:     string(result.Document.Status),
	})
}

func mapDocErr(err error) error {
	switch {
	case errors.Is(err, ErrDocumentNotFound):
		return httpx.ErrNotFound
	case errors.Is(err, ErrRetryNotAllowed):
		return httpx.ErrConflict
	default:
		return err
	}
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

func writeJSON(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}
