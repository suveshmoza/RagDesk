package dashboard

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
)

type DashboardHandler struct {
	service      *Service
	maxRangeDays int
}

type HandlerConfig struct {
	Service      *Service
	MaxRangeDays int
}

func NewDashboardHandler(cfg HandlerConfig) *DashboardHandler {
	return &DashboardHandler{service: cfg.Service, maxRangeDays: cfg.MaxRangeDays}
}

// GET /api/v1/dashboard/summary
func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) {
	authCtx, rng, ok := h.begin(w, r)
	if !ok {
		return
	}
	body, err := h.service.Summary(r.Context(), authCtx.OrgID, rng)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, body)
}

// GET /api/v1/dashboard/feedback-series
func (h *DashboardHandler) FeedbackSeries(w http.ResponseWriter, r *http.Request) {
	authCtx, rng, ok := h.begin(w, r)
	if !ok {
		return
	}
	body, err := h.service.FeedbackSeries(r.Context(), authCtx.OrgID, rng)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, body)
}

// GET /api/v1/dashboard/knowledge-gaps
func (h *DashboardHandler) KnowledgeGaps(w http.ResponseWriter, r *http.Request) {
	authCtx, rng, ok := h.begin(w, r)
	if !ok {
		return
	}
	limit := defaultGapLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxGapLimit {
			writeError(w, http.StatusBadRequest, "malformed request")
			return
		}
		limit = n
	}
	offset := 0
	if raw := r.URL.Query().Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			writeError(w, http.StatusBadRequest, "malformed request")
			return
		}
		offset = n
	}
	body, err := h.service.KnowledgeGaps(r.Context(), authCtx.OrgID, rng, limit, offset, authCtx.Role == auth.RoleAdmin)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, body)
}

func (h *DashboardHandler) begin(w http.ResponseWriter, r *http.Request) (auth.Context, Range, bool) {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return auth.Context{}, Range{}, false
	}
	q := r.URL.Query()
	rng, err := ParseRange(q.Get("from"), q.Get("to"), q.Get("tz"), time.Now(), h.maxRangeDays)
	if err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return auth.Context{}, Range{}, false
	}
	return authCtx, rng, true
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
