package feedback

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
)

type FeedbackHandler struct {
	service *Service
}

func NewFeedbackHandler(service *Service) *FeedbackHandler {
	return &FeedbackHandler{service: service}
}

// PUT /api/v1/queries/{id}/feedback
// The route applies the rate limit, Authenticate, and CSRF.
func (h *FeedbackHandler) UpsertFeedback(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	queryID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}

	var body upsertRequest
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}

	comment := ""
	if body.Comment != nil {
		comment = *body.Comment
	}
	fb, err := h.service.Upsert(r.Context(), Input{
		QueryID: queryID,
		UserID:  authCtx.UserID,
		OrgID:   authCtx.OrgID,
		Rating:  body.Rating,
		Comment: comment,
	})
	if err != nil {
		if errors.Is(err, ErrMalformed) {
			writeError(w, http.StatusBadRequest, "malformed request")
			return
		}
		if errors.Is(err, ErrQueryNotFound) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	out := feedbackResponse{QueryID: fb.QueryID, Rating: fb.Rating}
	if fb.Comment != "" {
		out.Comment = &fb.Comment
	}
	writeJSON(w, http.StatusOK, out)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
