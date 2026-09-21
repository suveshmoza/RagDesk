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

		// Org scope comes only from the authenticated session — never from
		// query, header, or body (org_id client values are ignored).
		doc, err := db.GetDocument(r.Context(), ac.OrgID, id)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "not found"})
				return
			}
			writeInternal(w)
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"id":          doc.ID,
			"org_id":      doc.OrgID,
			"title":       doc.Title,
			"source_type": doc.SourceType,
			"status":      doc.Status,
		})
	})
}
