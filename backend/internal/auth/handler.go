package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/httpx"
)

type Handler struct {
	service *Service
	cookies CookieOptions
}

func NewHandler(service *Service, cookieOpts CookieOptions) *Handler {
	return &Handler{
		service: service,
		cookies: cookieOpts,
	}
}

// TODO: Later
// func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {}

// POST /api/v1/auth/login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) error {
	body, err := httpx.DecodeJSON[LoginInput](w, r, 16<<10)
	if err != nil {
		return err
	}
	if strings.TrimSpace(body.OrgSlug) == "" || strings.TrimSpace(body.Email) == "" || body.Password == "" {
		return httpx.ErrBadJSON
	}
	if h == nil || h.service == nil {
		return &httpx.Error{Status: http.StatusInternalServerError, Message: "internal error"}
	}

	result, err := h.service.Login(r.Context(), body)
	if err != nil {
		return mapLoginErr(err)
	}

	SetSessionCookie(w, result.RawToken, result.Expires, h.cookies)
	SetCSRFCookie(w, result.CSRFToken, result.Expires, h.cookies)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(map[string]any{
		"user": publicUser(result.User),
	})
}

// POST /api/v1/auth/logout
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) error {
	if h != nil && h.service != nil {
		if rawToken, err := SessionTokenFromRequest(r); err == nil {
			_ = h.service.Logout(r.Context(), rawToken)
		}
	}
	opts := CookieOptions{}
	if h != nil {
		opts = h.cookies
	}
	ClearSessionCookie(w, opts)
	ClearCSRFCookie(w, opts)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// GET /api/v1/auth/me
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) error {
	authCtx, ok := ContextFromRequest(r.Context())
	if !ok {
		return httpx.ErrUnauthorized
	}
	if cookie, err := r.Cookie(CSRFCookieName); err != nil || cookie.Value == "" {
		if token, err := NewCSRFToken(); err == nil {
			expires := SessionExpires(time.Now(), DefaultSessionTTL)
			SetCSRFCookie(w, token, expires, h.cookies)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(map[string]any{
		"user": publicUser(User{ID: authCtx.UserID, Email: authCtx.Email, Role: authCtx.Role, OrgID: authCtx.OrgID}),
		"org": map[string]any{
			"slug": authCtx.OrgSlug,
			"name": authCtx.OrgName,
		},
	})
}

func mapLoginErr(err error) error {
	switch {
	case errors.Is(err, ErrMalformed):
		return httpx.ErrBadJSON
	case errors.Is(err, ErrInvalidCredentials):
		return &httpx.Error{Status: http.StatusUnauthorized, Message: "invalid credentials", Err: err}
	default:
		return err
	}
}

type userResponse struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
	Role  string    `json:"role"`
	OrgID uuid.UUID `json:"org_id"`
}

func publicUser(u User) userResponse {
	return userResponse{ID: u.ID, Email: u.Email, Role: u.Role, OrgID: u.OrgID}
}
