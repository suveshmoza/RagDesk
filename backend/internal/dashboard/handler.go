package dashboard

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/httpx"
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
func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) error {
	authCtx, rng, err := h.begin(r)
	if err != nil {
		return err
	}
	body, err := h.service.Summary(r.Context(), authCtx.OrgID, rng)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, body)
}

// GET /api/v1/dashboard/feedback-series
func (h *DashboardHandler) FeedbackSeries(w http.ResponseWriter, r *http.Request) error {
	authCtx, rng, err := h.begin(r)
	if err != nil {
		return err
	}
	body, err := h.service.FeedbackSeries(r.Context(), authCtx.OrgID, rng)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, body)
}

// GET /api/v1/dashboard/knowledge-gaps
func (h *DashboardHandler) KnowledgeGaps(w http.ResponseWriter, r *http.Request) error {
	authCtx, rng, err := h.begin(r)
	if err != nil {
		return err
	}
	limit := defaultGapLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxGapLimit {
			return httpx.ErrBadJSON
		}
		limit = n
	}
	offset := 0
	if raw := r.URL.Query().Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return httpx.ErrBadJSON
		}
		offset = n
	}
	body, err := h.service.KnowledgeGaps(r.Context(), authCtx.OrgID, rng, limit, offset, authCtx.Role == auth.RoleAdmin)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, body)
}

func (h *DashboardHandler) begin(r *http.Request) (auth.Context, Range, error) {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		return auth.Context{}, Range{}, httpx.ErrUnauthorized
	}
	q := r.URL.Query()
	rng, err := ParseRange(q.Get("from"), q.Get("to"), q.Get("tz"), time.Now(), h.maxRangeDays)
	if err != nil {
		return auth.Context{}, Range{}, httpx.ErrBadJSON
	}
	return authCtx, rng, nil
}

func writeJSON(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}
