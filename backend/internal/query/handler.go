package query

import (
	"errors"
	"net/http"

	"github.com/suveshmoza/ragdesk/backend/internal/auth"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/httpx"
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
func (h *QueryHandler) CreateQuery(w http.ResponseWriter, r *http.Request) error {
	authCtx, ok := auth.ContextFromRequest(r.Context())
	if !ok {
		return httpx.ErrUnauthorized
	}

	body, err := httpx.DecodeJSON[createQueryRequest](w, r, 1<<20)
	if err != nil {
		return err
	}
	question, err := retrieval.ValidateQuestion(body.Question, h.maxQuestionChars)
	if err != nil {
		return httpx.ErrBadJSON
	}

	userID := authCtx.UserID
	in := RunInput{
		OrgID:                  authCtx.OrgID,
		UserID:                 &userID,
		Question:               question,
		PromptVersion:          h.promptVersion,
		MaxTokens:              h.maxTokens,
		CostPromptUSDPer1M:     h.costPrompt,
		CostCompletionUSDPer1M: h.costCompletion,
	}

	q, err := h.service.Start(r.Context(), in)
	if err != nil {
		if errors.Is(err, ErrPipelineUnavailable) {
			return httpx.ErrUnavailable
		}
		return err
	}

	writer, err := sse.NewSSEWriter(w)
	if err != nil {
		h.service.Abort(r.Context(), q)
		return &httpx.Error{Status: http.StatusInternalServerError, Message: "streaming unsupported", Err: err}
	}
	stop := writer.StartHeartbeat(r.Context(), sse.DefaultHeartbeat)
	defer stop()
	h.service.Stream(r.Context(), q, in, SSESink{W: writer})
	return nil
}
