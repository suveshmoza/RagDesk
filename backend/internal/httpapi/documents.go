package httpapi

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func handleGetDocument(db *postgres.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "malformed request"})
			return
		}

		if db == nil {
			writeInternal(w)
			return
		}

		doc, err := db.GetDocument(r.Context(), ac.OrgID, id)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "not found"})
				return
			}
			writeInternal(w)
			return
		}

		includeContent := r.URL.Query().Get("include_content") == "1"
		if includeContent && ac.Role != auth.RoleAdmin {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "forbidden"})
			return
		}

		writeJSON(w, http.StatusOK, publicDocument(doc, includeContent))
	})
}
