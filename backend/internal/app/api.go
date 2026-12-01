package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/compat"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
	"github.com/suveshmoza/ragdesk/backend/internal/wiring"
)

func init() {
	observability.SetResultLabeler(providers.ResultLabel)
}

// RunAPI wires and serves the HTTP API until ctx is cancelled.
func RunAPI(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	if log == nil {
		log = slog.Default()
	}

	traceShutdown, err := observability.Setup(ctx, observability.TraceOptions{
		ServiceName: cfg.Observability.ServiceName,
		Endpoint:    cfg.Observability.Endpoint,
		AppEnv:      cfg.AppEnv,
		Logger:      log,
	})
	if err != nil {
		return fmt.Errorf("tracing: %w", err)
	}

	if strings.TrimSpace(cfg.Database.URL) == "" {
		_ = traceShutdown(context.Background())
		return fmt.Errorf("DATABASE_URL is required")
	}
	requireVector := cfg.Provider.Vector.Name == config.VectorPGVector
	openCtx, openCancel := context.WithTimeout(ctx, 10*time.Second)
	pool, err := postgres.OpenPool(openCtx, cfg.Database.URL)
	openCancel()
	if err != nil {
		_ = traceShutdown(context.Background())
		return fmt.Errorf("database pool: %w", err)
	}
	defer pool.Close()

	checkDB := func(c context.Context) error {
		return postgres.PingPool(c, pool, requireVector)
	}

	db := postgres.NewStore(pool)
	emb, err := wiring.NewEmbeddingClient(cfg)
	if err != nil {
		return fmt.Errorf("embedding client: %w", err)
	}
	if err := compat.CheckCompatibility(cfg, emb); err != nil {
		return fmt.Errorf("provider compatibility: %w", err)
	}
	vec, err := wiring.NewVectorStore(cfg, pool)
	if err != nil {
		return fmt.Errorf("vector store: %w", err)
	}
	if emb.ModelInfo().Dimensions != vec.Dimensions() {
		return fmt.Errorf("embedding model %s produces %d-dim vectors but vector store %s expects %d",
			emb.ModelInfo().Model, emb.ModelInfo().Dimensions, vec.Provider(), vec.Dimensions())
	}
	llmClient, err := wiring.NewLLMClient(cfg)
	if err != nil {
		return fmt.Errorf("llm client: %w", err)
	}
	docs := retrieval.AdaptStore(db)
	ret, err := retrieval.NewService(retrieval.ServiceDeps{
		Docs:    docs,
		Queries: docs,
		Embed:   emb,
		Vector:  vec,
		Config:  cfg,
		Log:     log,
	})
	if err != nil {
		return fmt.Errorf("retrieval service: %w", err)
	}
	asm, err := generation.NewAssembler(cfg)
	if err != nil {
		return fmt.Errorf("prompt assembler: %w", err)
	}
	pipeline := &httpapi.QueryPipeline{
		Retrieve: ret,
		Assemble: asm,
		LLM:      llmClient,
	}

	srv := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           httpapi.NewMux(cfg, log, checkDB, db, pipeline),
		ReadHeaderTimeout: 5 * time.Second,
	}
	metricsSrv := observability.NewMetricsServer(cfg.Observability.MetricsAddr)

	errCh := make(chan error, 1)
	go func() {
		log.Info("http listen", "addr", cfg.HTTP.Addr)
		errCh <- srv.ListenAndServe()
	}()
	go func() {
		log.Info("metrics listen", "addr", cfg.Observability.MetricsAddr)
		if err := metricsSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("metrics server", "err", err)
		}
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal")
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server failed: %w", err)
		}
	}

	shutCtx, shutCancel := context.WithTimeout(context.Background(), cfg.Shutdown)
	defer shutCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	if err := metricsSrv.Shutdown(shutCtx); err != nil {
		log.Error("metrics shutdown failed", "err", err)
	}
	if err := traceShutdown(shutCtx); err != nil {
		log.Error("trace shutdown failed", "err", err)
	}
	log.Info("shutdown complete")
	return nil
}
