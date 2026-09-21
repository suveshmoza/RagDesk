package httpapi

import (
	"net/http"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
)

func handleAdminPing() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.ContextFromRequest(r.Context()); !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
}
