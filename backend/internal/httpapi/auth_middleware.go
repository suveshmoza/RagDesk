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
