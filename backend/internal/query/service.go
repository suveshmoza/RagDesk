package query

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/dashboard"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

// Sink receives one SSE event. The handler writes the bytes.
type Sink interface {
	Event(name string, payload map[string]any) error
}

type Retriever interface {
	Retrieve(ctx context.Context, req retrieval.Request) (retrieval.Result, error)
}

type Assembler interface {
	Decide(in generation.AssembleInput) (generation.Decision, error)
	ToGenerateRequest(d generation.Decision, maxTokens int) (llm.GenerateRequest, bool)
}

type Service struct {
	repo     Repository
	retrieve Retriever
	assemble Assembler
	llm      llm.Client
	log      *slog.Logger
}

func NewService(repo Repository, retrieve Retriever, assemble Assembler, generator llm.Client, log *slog.Logger) *Service {
	return &Service{repo: repo, retrieve: retrieve, assemble: assemble, llm: generator, log: log}
}

type RunInput struct {
	OrgID                  uuid.UUID
	UserID                 uuid.UUID
	Question               string
	PromptVersion          string
	MaxTokens              int
	CostPromptUSDPer1M     float64
	CostCompletionUSDPer1M float64
}

// Start inserts the streaming query row. Stream writes the answer events.
func (s *Service) Start(ctx context.Context, in RunInput) (Query, error) {
	if err := s.ready(); err != nil {
		return Query{}, err
	}
	version := strings.TrimSpace(in.PromptVersion)
	if version == "" {
		version = generation.DefaultPromptVersion
	}
	info := s.llm.ModelInfo()
	row, err := s.repo.Create(ctx, NewQuery{
		OrgID:               in.OrgID,
		UserID:              in.UserID,
		Origin:              OriginLive,
		Question:            in.Question,
		Status:              StatusStreaming,
		LLMProvider:         info.Provider,
		LLMModel:            info.Model,
		PromptVersion:       version,
		QuestionFingerprint: dashboard.QuestionFingerprint(in.Question),
	})
	if err != nil && s.log != nil {
		s.log.ErrorContext(ctx, "create query", "err", err, "org_id", in.OrgID.String())
	}
	return row, err
}

// Abort marks a query failed before the stream starts.
func (s *Service) Abort(ctx context.Context, q Query) {
	s.finish(ctx, q.OrgID, q.ID, time.Now(), Finish{
		Status:    StatusFailed,
		ErrorCode: CodeInternal,
	})
}

func (s *Service) ready() error {
	if s == nil || s.repo == nil || s.retrieve == nil || s.assemble == nil || s.llm == nil {
		return ErrPipelineUnavailable
	}
	return nil
}

func (s *Service) finish(ctx context.Context, orgID, id uuid.UUID, started time.Time, finish Finish) {
	finish.Latency = time.Since(started)
	bg, cancel := observability.Detach(ctx, 5*time.Second)
	defer cancel()
	err := s.repo.Finish(bg, orgID, id, finish)
	if err != nil && !errors.Is(err, ErrQueryNotFound) && s.log != nil {
		s.log.ErrorContext(bg, "finish query", "err", err, "query_id", id.String(), "org_id", orgID.String())
	}
}
