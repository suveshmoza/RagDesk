package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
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
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)

	var input LoginInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
		return
	}
	if strings.TrimSpace(input.OrgSlug) == "" || strings.TrimSpace(input.Email) == "" || input.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
		return
	}
	if h == nil || h.service == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal error"})
		return
	}

	result, err := h.service.Login(r.Context(), input)
	if err != nil {
		writeLoginErr(w, err)
		return
	}

	SetSessionCookie(w, result.RawToken, result.Expires, h.cookies)
	SetCSRFCookie(w, result.CSRFToken, result.Expires, h.cookies)
	writeJSON(w, http.StatusOK, map[string]any{
		"user": publicUser(result.User),
	})
}

// POST /api/v1/auth/logout
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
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
}

// GET /api/v1/auth/me
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := ContextFromRequest(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
		return
	}
	if cookie, err := r.Cookie(CSRFCookieName); err != nil || cookie.Value == "" {
		if token, err := NewCSRFToken(); err == nil {
			expires := SessionExpires(time.Now(), DefaultSessionTTL)
			SetCSRFCookie(w, token, expires, h.cookies)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"user": publicUser(User{ID: authCtx.UserID, Email: authCtx.Email, Role: authCtx.Role, OrgID: authCtx.OrgID}),
		"org": map[string]any{
			"slug": authCtx.OrgSlug,
			"name": authCtx.OrgName,
		},
	})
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

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeLoginErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrMalformed):
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
	case errors.Is(err, ErrInvalidCredentials):
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid credentials"})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal error"})
	}
}
