package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

const (
	defaultFeedbackLimit  = 60
	defaultFeedbackWindow = time.Minute
	maxFeedbackComment    = 2000
)

type feedbackBody struct {
	Rating  int     `json:"rating"`
	Comment *string `json:"comment"`
}

func handleUpsertFeedback(db *postgres.Store, limiter *loginLimiter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac, ok := auth.ContextFromRequest(r.Context())
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
			return
		}
		if limiter != nil && !limiter.Allow(ac.UserID.String()) {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "too many requests"})
			return
		}
		if db == nil {
			writeInternal(w)
			return
		}

		queryID, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeMalformed(w)
			return
		}

		var body feedbackBody
		dec := json.NewDecoder(io.LimitReader(r.Body, 1<<16))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			writeMalformed(w)
			return
		}
		if body.Rating != -1 && body.Rating != 1 {
			writeMalformed(w)
			return
		}
		var comment *string
		if body.Comment != nil {
			c := strings.TrimSpace(*body.Comment)
			if utf8.RuneCountInString(c) > maxFeedbackComment {
				writeMalformed(w)
				return
			}
			if c != "" {
				comment = &c
			}
		}

		q, err := db.GetQuery(r.Context(), ac.OrgID, queryID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "not found"})
				return
			}
			writeInternal(w)
			return
		}
		_ = q // org ownership verified via GetQuery

		fb, err := db.UpsertFeedback(r.Context(), postgres.UpsertFeedbackParams{
			QueryID: queryID,
			UserID:  ac.UserID,
			Rating:  int16(body.Rating),
			Comment: comment,
		})
		if err != nil {
			writeInternal(w)
			return
		}

		out := map[string]any{
			"query_id": fb.QueryID.String(),
			"rating":   fb.Rating,
		}
		if fb.Comment != nil {
			out["comment"] = *fb.Comment
		}
		writeJSON(w, http.StatusOK, out)
	})
}
