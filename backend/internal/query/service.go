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

// DiscardSink drops every event. Eval uses it because it reads the Summary instead.
type DiscardSink struct{}

func (DiscardSink) Event(string, map[string]any) error { return nil }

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
	OrgID    uuid.UUID
	UserID   uuid.UUID
	Question string
	// Origin is OriginLive or OriginEval. Empty means OriginLive.
	Origin        string
	PromptVersion string
	MaxTokens     int
	// TopK overrides the retrieval candidate count when positive. Eval sets it.
	TopK                   int
	CostPromptUSDPer1M     float64
	CostCompletionUSDPer1M float64
}

// origin returns the stored origin, defaulting to live.
func (in RunInput) origin() (string, error) {
	switch in.Origin {
	case "", OriginLive:
		return OriginLive, nil
	case OriginEval:
		return OriginEval, nil
	default:
		return "", ErrInvalidOrigin
	}
}

// Ask runs the whole use case: it inserts the query row, then streams the answer into sink.
// The returned error is the failure that ended the run, or nil for an answer or an abstain.
// When the row was never created, Summary.QueryID is the zero UUID.
func (s *Service) Ask(ctx context.Context, in RunInput, sink Sink) (Summary, error) {
	q, err := s.Start(ctx, in)
	if err != nil {
		return Summary{}, err
	}
	sum := s.Stream(ctx, q, in, sink)
	return sum, sum.Err
}

// Start inserts the streaming query row. Stream writes the answer events.
func (s *Service) Start(ctx context.Context, in RunInput) (Query, error) {
	if err := s.ready(); err != nil {
		return Query{}, err
	}
	origin, err := in.origin()
	if err != nil {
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
		Origin:              origin,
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
