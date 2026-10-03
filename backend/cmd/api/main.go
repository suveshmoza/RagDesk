package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/httpapi"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
	"github.com/suveshmoza/ragdesk/backend/internal/wiring"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		os.Stderr.WriteString("config error: " + err.Error() + "\n")
		os.Exit(1)
	}

	log := observability.NewLogger(cfg.LogLevel)
	log.Info("starting api", "config", cfg.Redacted())

	traceShutdown, err := observability.Setup(context.Background(), observability.TraceOptions{
		ServiceName: cfg.Observability.ServiceName,
		Endpoint:    cfg.Observability.Endpoint,
		AppEnv:      cfg.AppEnv,
		Logger:      log,
	})
	if err != nil {
		log.Error("tracing", "err", err)
		os.Exit(1)
	}

	requireVector := cfg.Provider.Vector.Name == config.VectorPGVector
	var pool *pgxpool.Pool
	if strings.TrimSpace(cfg.Database.URL) != "" {
		openCtx, openCancel := context.WithTimeout(context.Background(), 10*time.Second)
		pool, err = postgres.OpenPool(openCtx, cfg.Database.URL)
		openCancel()
		if err != nil {
			log.Error("database pool", "err", err)
			os.Exit(1)
		}
		defer pool.Close()
	}

	checkDB := func(ctx context.Context) error {
		if pool != nil {
			return postgres.PingPool(ctx, pool, requireVector)
		}
		return postgres.Ping(ctx, cfg.Database.URL, requireVector)
	}

	var db *postgres.Store
	var pipeline *httpapi.QueryPipeline
	if pool != nil {
		db = postgres.NewStore(pool)

		emb, err := wiring.NewEmbeddingClient(cfg)
		if err != nil {
			log.Error("embedding client", "err", err)
			os.Exit(1)
		}
		vec, err := wiring.NewVectorStore(cfg, pool)
		if err != nil {
			log.Error("vector store", "err", err)
			os.Exit(1)
		}
		llmClient, err := wiring.NewLLMClient(cfg)
		if err != nil {
			log.Error("llm client", "err", err)
			os.Exit(1)
		}
		ret, err := retrieval.NewService(retrieval.ServiceDeps{
			Docs:    db,
			Queries: db,
			Embed:   emb,
			Vector:  vec,
			Config:  cfg,
			Log:     log,
		})
		if err != nil {
			log.Error("retrieval service", "err", err)
			os.Exit(1)
		}
		asm, err := generation.NewAssembler(cfg)
		if err != nil {
			log.Error("prompt assembler", "err", err)
			os.Exit(1)
		}
		pipeline = &httpapi.QueryPipeline{
			Retrieve: ret,
			Assemble: asm,
			LLM:      llmClient,
		}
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

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Info("shutdown signal", "signal", sig.String())
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "err", err)
			os.Exit(1)
		}
	}

	shutCtx, shutCancel := context.WithTimeout(context.Background(), cfg.Shutdown)
	defer shutCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		log.Error("graceful shutdown failed", "err", err)
		os.Exit(1)
	}
	if err := metricsSrv.Shutdown(shutCtx); err != nil {
		log.Error("metrics shutdown failed", "err", err)
	}
	if err := traceShutdown(shutCtx); err != nil {
		log.Error("trace shutdown failed", "err", err)
	}
	log.Info("shutdown complete")
}
