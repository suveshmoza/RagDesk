package httpapi

import (
	"net/http"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
)

func handleMe(cfg config.Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}

		csrfCookie, err := r.Cookie(auth.CSRFCookieName)
		if err != nil || csrfCookie.Value == "" {
			if token, err := auth.NewCSRFToken(); err == nil {
				expires := auth.SessionExpires(time.Now(), sessionTTL(cfg))
				auth.SetCSRFCookie(w, token, expires, cookieOpts(cfg))
			}
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"user": publicUser(ac.UserID, ac.Email, ac.Role, ac.OrgID),
			"org": map[string]any{
				"slug": ac.OrgSlug,
				"name": ac.OrgName,
			},
		})
	})
}
