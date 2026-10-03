package httpapi

import (
	"net/http"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func handleLogout(cfg config.Config, db *postgres.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if raw, err := auth.SessionTokenFromRequest(r); err == nil && db != nil {
			_ = db.DeleteSessionByTokenHash(r.Context(), auth.HashSessionToken(raw))
		}

		opts := cookieOpts(cfg)
		auth.ClearSessionCookie(w, opts)
		auth.ClearCSRFCookie(w, opts)
		w.WriteHeader(http.StatusNoContent)
	})
}
