package feedback

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/httpx"
)

type FeedbackHandler struct {
	service *Service
}

func NewFeedbackHandler(service *Service) *FeedbackHandler {
	return &FeedbackHandler{service: service}
}

// UpsertFeedback handles PUT /api/v1/queries/{id}/feedback.
// The route applies the rate limit, Authenticate, and CSRF.
func (h *FeedbackHandler) UpsertFeedback(w http.ResponseWriter, r *http.Request) error {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		return httpx.ErrUnauthorized
	}

	queryID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httpx.ErrBadJSON
	}

	body, err := httpx.DecodeJSON[upsertRequest](w, r, 1<<16)
	if err != nil {
		return err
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
		return mapUpsertErr(err)
	}

	out := feedbackResponse{QueryID: fb.QueryID, Rating: fb.Rating}
	if fb.Comment != "" {
		out.Comment = &fb.Comment
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(out)
}

func mapUpsertErr(err error) error {
	switch {
	case errors.Is(err, ErrMalformed):
		return httpx.ErrBadJSON
	case errors.Is(err, ErrQueryNotFound):
		return httpx.ErrNotFound
	default:
		return err
	}
}
