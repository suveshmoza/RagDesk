package query

import (
	"time"

	"github.com/google/uuid"
)

const (
	OriginLive = "live"
	OriginEval = "eval"

	StatusStreaming = "streaming"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"

	CodeCancelled           = "cancelled"
	CodeProviderTimeout     = "provider_timeout"
	CodeProviderUnavailable = "provider_unavailable"
	CodeRetrievalFailed     = "retrieval_failed"
	CodeInternal            = "internal"
	CodeInvalidRequest      = "invalid_request"
)

type Query struct {
	ID                  uuid.UUID
	OrgID               uuid.UUID
	UserID              uuid.UUID
	Origin              string
	Question            string
	Answer              string
	Status              string
	LLMProvider         string
	LLMModel            string
	PromptVersion       string
	PromptTokens        int
	CompletionTokens    int
	Latency             time.Duration
	AnswerabilityScore  *float64
	ErrorCode           string
	CreatedAt           time.Time
	Abstained           bool
	QuestionFingerprint string
}

type NewQuery struct {
	OrgID               uuid.UUID
	UserID              uuid.UUID
	Origin              string
	Question            string
	Status              string
	LLMProvider         string
	LLMModel            string
	PromptVersion       string
	QuestionFingerprint string
}

type Finish struct {
	Status             string
	Answer             string
	PromptTokens       int
	CompletionTokens   int
	Latency            time.Duration
	AnswerabilityScore *float64
	ErrorCode          string
	Abstained          bool
}
