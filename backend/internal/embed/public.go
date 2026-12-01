package embed

import (
	"errors"
	"net/http"
	"strings"

	"github.com/suveshmoza/ragdesk/backend/internal/platform/httpx"
	"github.com/suveshmoza/ragdesk/backend/internal/query"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/sse"
)

const ParentOriginHeader = "X-Embed-Parent-Origin"

// PublicHandler serves unauthenticated widget asks authenticated by embed token.
type PublicHandler struct {
	tokens           *Service
	queries          *query.Service
	maxQuestionChars int
	maxTokens        int
	promptVersion    string
	costPrompt       float64
	costCompletion   float64
	allow            func(tokenID string, limit int) bool
}

type PublicHandlerConfig struct {
	Tokens                 *Service
	Queries                *query.Service
	MaxQuestionChars       int
	MaxTokens              int
	PromptVersion          string
	CostPromptUSDPer1M     float64
	CostCompletionUSDPer1M float64
	// Allow reports whether tokenID may proceed given its per-minute limit.
	Allow func(tokenID string, limitPerMinute int) bool
}

func NewPublicHandler(cfg PublicHandlerConfig) *PublicHandler {
	return &PublicHandler{
		tokens:           cfg.Tokens,
		queries:          cfg.Queries,
		maxQuestionChars: cfg.MaxQuestionChars,
		maxTokens:        cfg.MaxTokens,
		promptVersion:    cfg.PromptVersion,
		costPrompt:       cfg.CostPromptUSDPer1M,
		costCompletion:   cfg.CostCompletionUSDPer1M,
		allow:            cfg.Allow,
	}
}

type publicAskRequest struct {
	Question string `json:"question"`
}

// CreateQuery handles POST /api/v1/public/queries (Bearer embed token + parent origin).
func (h *PublicHandler) CreateQuery(w http.ResponseWriter, r *http.Request) error {
	if h == nil || h.tokens == nil || h.queries == nil {
		return httpx.ErrUnavailable
	}

	raw, err := bearerToken(r.Header.Get("Authorization"))
	if err != nil {
		return httpx.ErrUnauthorized
	}
	parent := strings.TrimSpace(r.Header.Get(ParentOriginHeader))
	if parent == "" {
		return &httpx.Error{Status: http.StatusBadRequest, Message: "missing parent origin"}
	}

	tok, err := h.tokens.Authenticate(r.Context(), raw, parent)
	if err != nil {
		switch {
		case errors.Is(err, ErrOriginDenied):
			return &httpx.Error{Status: http.StatusForbidden, Message: "origin not allowed"}
		case errors.Is(err, ErrTokenRevoked), errors.Is(err, ErrUnauthorized), errors.Is(err, ErrMissingToken):
			return httpx.ErrUnauthorized
		default:
			return err
		}
	}

	if h.allow != nil && !h.allow(tok.ID.String(), tok.RateLimitPerMinute) {
		return &httpx.Error{Status: http.StatusTooManyRequests, Message: "too many requests"}
	}

	body, err := httpx.DecodeJSON[publicAskRequest](w, r, 1<<20)
	if err != nil {
		return err
	}
	question, err := retrieval.ValidateQuestion(body.Question, h.maxQuestionChars)
	if err != nil {
		return httpx.ErrBadJSON
	}

	tokenID := tok.ID
	in := query.RunInput{
		OrgID:                  tok.OrgID,
		EmbedTokenID:           &tokenID,
		Question:               question,
		Origin:                 query.OriginEmbed,
		PromptVersion:          h.promptVersion,
		MaxTokens:              h.maxTokens,
		CostPromptUSDPer1M:     h.costPrompt,
		CostCompletionUSDPer1M: h.costCompletion,
	}

	q, err := h.queries.Start(r.Context(), in)
	if err != nil {
		if errors.Is(err, query.ErrPipelineUnavailable) {
			return httpx.ErrUnavailable
		}
		return err
	}

	writer, err := sse.NewSSEWriter(w)
	if err != nil {
		h.queries.Abort(r.Context(), q)
		return &httpx.Error{Status: http.StatusInternalServerError, Message: "streaming unsupported", Err: err}
	}
	stop := writer.StartHeartbeat(r.Context(), sse.DefaultHeartbeat)
	defer stop()
	h.queries.Stream(r.Context(), q, in, query.SSESink{W: writer})
	return nil
}

func bearerToken(header string) (string, error) {
	header = strings.TrimSpace(header)
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", ErrMissingToken
	}
	raw := strings.TrimSpace(header[len(prefix):])
	if raw == "" {
		return "", ErrMissingToken
	}
	return raw, nil
}
