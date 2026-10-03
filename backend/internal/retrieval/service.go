package retrieval

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/compat"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
)

const (
	StageEmbed   = "embed"
	StageSearch  = "search"
	StageFetch   = "fetch"
	StageRerank  = "rerank"
	StagePersist = "persist"
)

// Request is a retrieval call. OrgID must come from the session, never the client body.
type Request struct {
	OrgID              uuid.UUID
	UserID             uuid.UUID // audit only in 7.1; required by callers that persist under a query
	Question           string
	QueryID            *uuid.UUID // optional: when set, persist query_retrievals
	TopK               int
	MaxContextChunks   int
	ContextTokenBudget int
	HybridRerank       *bool
}

// Result is the ranked retrieval output for prompt assembly / SSE (7.2–7.3).
//
// ContextCoverage = min(1, selected_tokens / ContextTokenBudget) using
// ingestion.CountTokens on selected Content. It is a raw budgeting signal for
// 7.2 answerability — not a probability of correctness. Empty selection → 0.
type Result struct {
	Hits              []ChunkHit
	Selected          []ChunkHit
	EmbeddingModel    string
	EmbeddingProvider string
	TopK              int
	ContextCoverage   float64
}

// Service orchestrates validate → embed → search → hydrate → rerank → budget → persist.
type Service struct {
	docs    DocumentStore
	queries QueryRetrievalStore
	emb     embedding.Client
	vec     vector.Store
	cfg     config.Config
	log     *slog.Logger
}

// ServiceDeps wires Service dependencies.
type ServiceDeps struct {
	Docs    DocumentStore
	Queries QueryRetrievalStore // may be nil when QueryID is never set
	Embed   embedding.Client
	Vector  vector.Store
	Config  config.Config
	Log     *slog.Logger
}

func NewService(deps ServiceDeps) (*Service, error) {
	if deps.Docs == nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "document store is required")
	}
	if deps.Embed == nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "embedding client is required")
	}
	if deps.Vector == nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "vector store is required")
	}
	cfg := applyRetrievalDefaults(deps.Config)
	return &Service{
		docs:    deps.Docs,
		queries: deps.Queries,
		emb:     deps.Embed,
		vec:     deps.Vector,
		cfg:     cfg,
		log:     deps.Log,
	}, nil
}

func applyRetrievalDefaults(cfg config.Config) config.Config {
	if cfg.Retrieval.MaxQuestionChars <= 0 {
		cfg.Retrieval.MaxQuestionChars = 4000
	}
	if cfg.Retrieval.EmbedTimeout <= 0 {
		cfg.Retrieval.EmbedTimeout = 30 * time.Second
	}
	if cfg.Retrieval.TopK <= 0 {
		cfg.Retrieval.TopK = 8
	}
	if cfg.Retrieval.MaxContextChunks <= 0 {
		cfg.Retrieval.MaxContextChunks = 6
	}
	if cfg.Retrieval.ContextTokenBudget <= 0 {
		cfg.Retrieval.ContextTokenBudget = 3000
	}
	if cfg.Retrieval.HybridVectorWeight < 0 || cfg.Retrieval.HybridVectorWeight > 1 {
		cfg.Retrieval.HybridVectorWeight = 0.7
	} else if cfg.Retrieval.HybridVectorWeight == 0 && !cfg.Retrieval.HybridRerank {
		// Zero-value Config: weight unused until hybrid on; still set Load() default.
		cfg.Retrieval.HybridVectorWeight = 0.7
	}
	return cfg
}

// Retrieve runs the full 7.1 pipeline. Never logs question text or chunk bodies.
func (s *Service) Retrieve(ctx context.Context, req Request) (Result, error) {
	var out Result
	if s == nil {
		return out, providers.NewError(providers.KindInvalidRequest, "retrieval service is required")
	}
	if req.OrgID == uuid.Nil {
		return out, providers.NewError(providers.KindInvalidRequest, "org_id is required")
	}

	topK := req.TopK
	if topK <= 0 {
		topK = s.cfg.Retrieval.TopK
	}
	maxChunks := req.MaxContextChunks
	if maxChunks <= 0 {
		maxChunks = s.cfg.Retrieval.MaxContextChunks
	}
	tokenBudget := req.ContextTokenBudget
	if tokenBudget <= 0 {
		tokenBudget = s.cfg.Retrieval.ContextTokenBudget
	}
	hybrid := s.cfg.Retrieval.HybridRerank
	if req.HybridRerank != nil {
		hybrid = *req.HybridRerank
	}

	clean, err := ValidateQuestion(req.Question, s.cfg.Retrieval.MaxQuestionChars)
	if err != nil {
		return out, err
	}

	ctx, span := observability.Start(ctx, "retrieval.retrieve",
		observability.AttrOrgID.String(req.OrgID.String()),
	)
	defer span.End()
	if req.QueryID != nil {
		span.SetAttributes(observability.AttrQueryID.String(req.QueryID.String()))
	}

	expectedDim := compat.ExpectedEmbeddingDimension(s.cfg)
	if expectedDim <= 0 {
		// Tests may set EmbeddingDimension without a full provider profile.
		if info := s.emb.ModelInfo(); info.Dimensions > 0 {
			expectedDim = info.Dimensions
		}
	}

	attrs := s.baseAttrs(ctx, req, topK)

	start := time.Now()
	stageCtx, stageSpan := observability.Start(ctx, "retrieval.embed")
	embedded, err := EmbedQuestion(stageCtx, s.emb, clean, expectedDim, s.cfg.Retrieval.EmbedTimeout)
	observability.End(stageSpan, err)
	s.observeStage(ctx, StageEmbed, time.Since(start), attrs)
	if err != nil {
		observability.End(span, err)
		return out, err
	}
	attrs = append(attrs, slog.String("embedding_model", embedded.Model))
	span.SetAttributes(
		observability.AttrEmbeddingProvider.String(embedded.Provider),
		observability.AttrEmbeddingModel.String(embedded.Model),
	)

	start = time.Now()
	stageCtx, stageSpan = observability.Start(ctx, "retrieval.search")
	candidates, err := SearchVectors(stageCtx, s.vec, req.OrgID, embedded.Vector, topK)
	observability.End(stageSpan, err)
	s.observeStage(ctx, StageSearch, time.Since(start), attrs)
	if err != nil {
		observability.End(span, err)
		return out, err
	}

	start = time.Now()
	stageCtx, stageSpan = observability.Start(ctx, "retrieval.fetch")
	hits, err := HydrateTrusted(stageCtx, s.docs, req.OrgID, candidates)
	observability.End(stageSpan, err)
	s.observeStage(ctx, StageFetch, time.Since(start), attrs)
	if err != nil {
		observability.End(span, err)
		return out, err
	}

	start = time.Now()
	hits = ApplyRerank(hits, clean, hybrid, s.cfg.Retrieval.HybridVectorWeight)
	s.observeStage(ctx, StageRerank, time.Since(start), attrs)

	hits = SelectContext(hits, maxChunks, tokenBudget, s.cfg.Retrieval.MinVectorScore)
	selected := SelectedHits(hits)

	if req.QueryID != nil {
		if s.queries == nil {
			err = providers.NewError(providers.KindInvalidRequest, "query store is required when query_id is set")
			observability.End(span, err)
			return out, err
		}
		start = time.Now()
		stageCtx, stageSpan = observability.Start(ctx, "retrieval.persist")
		err = PersistRetrievals(stageCtx, s.queries, req.OrgID, req.QueryID, hits)
		observability.End(stageSpan, err)
		s.observeStage(ctx, StagePersist, time.Since(start), attrs)
		if err != nil {
			observability.End(span, err)
			return out, err
		}
	}

	out = Result{
		Hits:              hits,
		Selected:          selected,
		EmbeddingModel:    embedded.Model,
		EmbeddingProvider: embedded.Provider,
		TopK:              topK,
		ContextCoverage:   contextCoverage(selected, tokenBudget),
	}
	s.observeTotals(ctx, attrs, len(hits), len(selected))
	return out, nil
}

func contextCoverage(selected []ChunkHit, tokenBudget int) float64 {
	if len(selected) == 0 || tokenBudget <= 0 {
		return 0
	}
	tokens := 0
	for _, h := range selected {
		tokens += ingestion.CountTokens(h.Content)
	}
	cov := float64(tokens) / float64(tokenBudget)
	if cov > 1 {
		return 1
	}
	return cov
}

func (s *Service) baseAttrs(ctx context.Context, req Request, topK int) []any {
	attrs := []any{
		slog.String("org_id", req.OrgID.String()),
		slog.Int("top_k", topK),
	}
	if req.QueryID != nil {
		attrs = append(attrs, slog.String("query_id", req.QueryID.String()))
	}
	if id := observability.RequestIDFromContext(ctx); id != "" {
		attrs = append(attrs, slog.String("request_id", id))
	}
	return attrs
}

func (s *Service) observeStage(ctx context.Context, stage string, d time.Duration, attrs []any) {
	if s.log == nil {
		return
	}
	args := append([]any{
		slog.String("stage", stage),
		slog.Float64("duration_seconds", d.Seconds()),
	}, attrs...)
	s.log.InfoContext(ctx, "retrieval_stage_duration_seconds", args...)
}

func (s *Service) observeTotals(ctx context.Context, attrs []any, hitCount, selectedCount int) {
	if s.log == nil {
		return
	}
	hitArgs := append([]any{slog.Int("count", hitCount), slog.Int("hit_count", hitCount), slog.Int("selected_count", selectedCount)}, attrs...)
	s.log.InfoContext(ctx, "retrieval_hits_total", hitArgs...)

	selArgs := append([]any{slog.Int("count", selectedCount), slog.Int("hit_count", hitCount), slog.Int("selected_count", selectedCount)}, attrs...)
	s.log.InfoContext(ctx, "retrieval_selected_total", selArgs...)

	if hitCount == 0 {
		emptyArgs := append([]any{slog.Int("hit_count", 0), slog.Int("selected_count", 0)}, attrs...)
		s.log.InfoContext(ctx, "retrieval_empty_total", emptyArgs...)
	}
}
