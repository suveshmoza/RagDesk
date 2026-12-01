package embed

import (
	"encoding/json/v2"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type createTokenRequest struct {
	Name               string   `json:"name"`
	AllowedOrigins     []string `json:"allowed_origins"`
	RateLimitPerMinute int      `json:"rate_limit_per_minute"`
}

type tokenResponse struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	TokenPrefix        string    `json:"token_prefix"`
	AllowedOrigins     []string  `json:"allowed_origins"`
	RateLimitPerMinute int       `json:"rate_limit_per_minute"`
	RevokedAt          *string   `json:"revoked_at,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	RawToken           string    `json:"raw_token,omitempty"`
}

// Create handles POST /api/v1/admin/embed-tokens.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) error {
	ac, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		return httpx.ErrUnauthorized
	}
	body, err := httpx.DecodeJSON[createTokenRequest](w, r, 1<<16)
	if err != nil {
		return err
	}
	res, err := h.service.Create(r.Context(), CreateInput{
		OrgID:              ac.OrgID,
		CreatedByUserID:    ac.UserID,
		Name:               body.Name,
		AllowedOrigins:     body.AllowedOrigins,
		RateLimitPerMinute: body.RateLimitPerMinute,
	})
	if err != nil {
		if errors.Is(err, ErrInvalidInput) {
			return httpx.ErrBadJSON
		}
		return err
	}
	return writeJSON(w, http.StatusCreated, toResponse(res.Token, res.Raw))
}

// List handles GET /api/v1/admin/embed-tokens.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) error {
	ac, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		return httpx.ErrUnauthorized
	}
	items, err := h.service.List(r.Context(), ac.OrgID)
	if err != nil {
		return err
	}
	out := make([]tokenResponse, 0, len(items))
	for _, tok := range items {
		out = append(out, toResponse(tok, ""))
	}
	return writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// Revoke handles DELETE /api/v1/admin/embed-tokens/{id}.
func (h *Handler) Revoke(w http.ResponseWriter, r *http.Request) error {
	ac, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		return httpx.ErrUnauthorized
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httpx.ErrBadJSON
	}
	tok, err := h.service.Revoke(r.Context(), ac.OrgID, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return httpx.ErrNotFound
		}
		return err
	}
	return writeJSON(w, http.StatusOK, toResponse(tok, ""))
}

func toResponse(tok Token, raw string) tokenResponse {
	var revoked *string
	if tok.RevokedAt != nil {
		s := tok.RevokedAt.UTC().Format(time.RFC3339Nano)
		revoked = &s
	}
	return tokenResponse{
		ID:                 tok.ID.String(),
		Name:               tok.Name,
		TokenPrefix:        tok.TokenPrefix,
		AllowedOrigins:     tok.AllowedOrigins,
		RateLimitPerMinute: tok.RateLimitPerMinute,
		RevokedAt:          revoked,
		CreatedAt:          tok.CreatedAt.UTC(),
		RawToken:           raw,
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.MarshalWrite(w, body)
}
