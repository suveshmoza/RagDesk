package query

import (
	"time"

	"github.com/google/uuid"
)

const (
	OriginLive  = "live"
	OriginEval  = "eval"
	OriginEmbed = "embed"

	CodeCancelled           = "cancelled"
	CodeProviderTimeout     = "provider_timeout"
	CodeProviderUnavailable = "provider_unavailable"
	CodeRetrievalFailed     = "retrieval_failed"
	CodeInternal            = "internal"
	CodeInvalidRequest      = "invalid_request"
)

type Status string

const (
	StatusStreaming Status = "streaming"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

func (s Status) String() string { return string(s) }

type Query struct {
	ID                  uuid.UUID
	OrgID               uuid.UUID
	UserID              *uuid.UUID
	EmbedTokenID        *uuid.UUID
	Origin              string
	Question            string
	Answer              string
	Status              Status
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
	UserID              *uuid.UUID
	EmbedTokenID        *uuid.UUID
	Origin              string
	Question            string
	Status              Status
	LLMProvider         string
	LLMModel            string
	PromptVersion       string
	QuestionFingerprint string
}

type Finish struct {
	Status             Status
	Answer             string
	PromptTokens       int
	CompletionTokens   int
	Latency            time.Duration
	AnswerabilityScore *float64
	ErrorCode          string
	Abstained          bool
}
