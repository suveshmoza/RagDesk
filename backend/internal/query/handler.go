package query

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/sse"
)

type QueryHandler struct {
	service          *Service
	maxQuestionChars int
	maxTokens        int
	promptVersion    string
	costPrompt       float64
	costCompletion   float64
}

type HandlerConfig struct {
	Service                *Service
	MaxQuestionChars       int
	MaxTokens              int
	PromptVersion          string
	CostPromptUSDPer1M     float64
	CostCompletionUSDPer1M float64
}

func NewQueryHandler(cfg HandlerConfig) *QueryHandler {
	return &QueryHandler{
		service:          cfg.Service,
		maxQuestionChars: cfg.MaxQuestionChars,
		maxTokens:        cfg.MaxTokens,
		promptVersion:    cfg.PromptVersion,
		costPrompt:       cfg.CostPromptUSDPer1M,
		costCompletion:   cfg.CostCompletionUSDPer1M,
	}
}

// POST /api/v1/queries
func (h *QueryHandler) CreateQuery(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var body createQueryRequest
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}
	question, err := retrieval.ValidateQuestion(body.Question, h.maxQuestionChars)
	if err != nil {
		writeError(w, http.StatusBadRequest, "malformed request")
		return
	}

	in := RunInput{
		OrgID:                  authCtx.OrgID,
		UserID:                 authCtx.UserID,
		Question:               question,
		PromptVersion:          h.promptVersion,
		MaxTokens:              h.maxTokens,
		CostPromptUSDPer1M:     h.costPrompt,
		CostCompletionUSDPer1M: h.costCompletion,
	}

	q, err := h.service.Start(r.Context(), in)

	if err != nil {
		if errors.Is(err, ErrPipelineUnavailable) {
			writeError(w, http.StatusServiceUnavailable, "query pipeline unavailable")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	sink, err := sse.NewSSEWriter(w)
	if err != nil {
		h.service.Abort(r.Context(), q)
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	stop := sink.StartHeartbeat(r.Context(), sse.DefaultHeartbeat)
	defer stop()
	h.service.Stream(r.Context(), q, in, sink)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
