package httpapi

import (
	"errors"
	"net/http"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

// Authenticate looks up a session cookie and attaches auth.Context when valid.
// Missing or expired sessions continue as anonymous; RequireAuth rejects those.
func Authenticate(db *postgres.Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := auth.SessionTokenFromRequest(r)
		if err != nil || db == nil {
			next.ServeHTTP(w, r)
			return
		}

		row, err := db.GetSessionWithUser(r.Context(), auth.HashSessionToken(raw))
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				next.ServeHTTP(w, r)
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal error"})
			return
		}

		ctx := auth.WithContext(r.Context(), auth.Context{
			UserID:    row.User.ID,
			OrgID:     row.User.OrgID,
			OrgSlug:   row.Organization.Slug,
			OrgName:   row.Organization.Name,
			Role:      row.User.Role,
			Email:     row.User.Email,
			SessionID: row.Session.ID,
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAuth rejects requests that have no auth.Context with 401 JSON.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.ContextFromRequest(r.Context()); !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireRole rejects authenticated callers whose role is not one of allowed.
// Call after RequireAuth. Mismatch → 403; missing context → 401.
func RequireRole(allowed ...string) func(http.Handler) http.Handler {
	set := make(map[string]struct{}, len(allowed))
	for _, role := range allowed {
		set[role] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ac, ok := auth.ContextFromRequest(r.Context())
			if !ok {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
				return
			}
			if _, ok := set[ac.Role]; !ok {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "forbidden"})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireCSRF rejects mutating requests whose X-CSRF-Token header does not
// match the ragdesk_csrf cookie (double-submit). Safe methods pass through.
func RequireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if csrfSafeMethod(r.Method) {
			next.ServeHTTP(w, r)
			return
		}
		if !validCSRFRequest(r) {
			writeForbiddenCSRF(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// requireCSRFWhenAuthed applies RequireCSRF only when a session was resolved.
// Anonymous soft-logout can clear cookies without a CSRF token.
func requireCSRFWhenAuthed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.ContextFromRequest(r.Context()); ok {
			if !csrfSafeMethod(r.Method) && !validCSRFRequest(r) {
				writeForbiddenCSRF(w)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func csrfSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

func validCSRFRequest(r *http.Request) bool {
	cookie, err := r.Cookie(auth.CSRFCookieName)
	cookieVal := ""
	if err == nil {
		cookieVal = cookie.Value
	}
	return auth.ValidCSRF(cookieVal, r.Header.Get(auth.CSRFCookieHeader))
}
