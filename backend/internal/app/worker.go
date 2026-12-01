package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/compat"
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
	"github.com/suveshmoza/ragdesk/backend/internal/wiring"
)

const (
	claimLease   = time.Minute
	idlePoll     = 30 * time.Second // fallback when LISTEN reconnects or misses a NOTIFY
	claimTimeout = 15 * time.Second
	jobTimeout   = 10 * time.Minute
)

// RunWorker wires and runs the ingest worker until ctx is cancelled.
func RunWorker(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	if log == nil {
		log = slog.Default()
	}
	workerID := cfg.Ingest.WorkerID
	if workerID == "" {
		workerID = "ingest-worker"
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

	openCtx, openCancel := context.WithTimeout(ctx, 10*time.Second)
	pool, err := postgres.OpenPool(openCtx, cfg.Database.URL)
	openCancel()
	if err != nil {
		_ = traceShutdown(context.Background())
		return fmt.Errorf("database pool: %w", err)
	}
	defer pool.Close()

	db := postgres.NewStore(pool)
	svc := db.Jobs()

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

	pipelineDB := ingestion.AdaptStore(db)
	pipe, err := ingestion.NewPipeline(ingestion.Config{
		DB:     pipelineDB,
		Jobs:   svc,
		Embed:  emb,
		Vector: vec,
		Chunk: ingestion.ChunkConfig{
			Version:       cfg.Ingest.ChunkerVersion,
			TargetTokens:  cfg.Ingest.ChunkTargetTokens,
			MaxTokens:     cfg.Ingest.ChunkMaxTokens,
			OverlapTokens: cfg.Ingest.ChunkOverlapTokens,
		},
		EmbedConcurrency: cfg.Ingest.EmbedConcurrency,
		Lease:            claimLease,
		Log:              log,
	})
	if err != nil {
		return fmt.Errorf("pipeline: %w", err)
	}

	reconciler := ingestion.NewReconciler(ingestion.ReconcileConfig{
		DB:                 pipelineDB,
		Jobs:               svc,
		StuckDeletingAfter: cfg.Ingest.ReconcileStuckDeletingAfter,
		Log:                log,
	})

	processor := jobs.MapProcessor(map[jobs.Operation]jobs.HandlerFunc{
		jobs.OperationIndex: func(ctx context.Context, job jobs.Job, workerID string) error {
			return pipe.ProcessIndex(ctx, &job, workerID)
		},
		jobs.OperationDelete: func(ctx context.Context, job jobs.Job, workerID string) error {
			return pipe.ProcessDelete(ctx, &job, workerID)
		},
	})

	waker, err := postgres.NewListenWaker(ctx, pool)
	if err != nil {
		return fmt.Errorf("job waker: %w", err)
	}
	runner, err := jobs.NewRunner(jobs.RunnerConfig{
		Service:     svc,
		Processor:   processor,
		WorkerID:    workerID,
		Lease:       claimLease,
		IdlePoll:    idlePoll,
		ClaimWait:   claimTimeout,
		JobTimeout:  jobTimeout,
		Waker:       waker,
		IsPermanent: ingestion.IsPermanent,
		Log:         log,
	})
	if err != nil {
		return fmt.Errorf("job runner: %w", err)
	}

	metricsSrv := observability.NewMetricsServer(cfg.Observability.MetricsAddr)
	go func() {
		log.Info("metrics listen", "addr", cfg.Observability.MetricsAddr)
		if err := metricsSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("metrics server", "err", err)
		}
	}()
	go publishQueueGauges(ctx, log, db)
	go runReconcile(ctx, log, reconciler, cfg.Ingest.ReconcileEvery)

	log.Info("worker loop running", "worker_id", workerID)
	_ = runner.Run(ctx)

	shutCtx, shutCancel := context.WithTimeout(context.Background(), cfg.Shutdown)
	defer shutCancel()
	if err := metricsSrv.Shutdown(shutCtx); err != nil {
		log.Error("metrics shutdown failed", "err", err)
	}
	if err := traceShutdown(shutCtx); err != nil {
		log.Error("trace shutdown failed", "err", err)
	}
	log.Info("shutdown complete")
	return nil
}

type logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
}

func runReconcile(ctx context.Context, log logger, reconciler *ingestion.Reconciler, every time.Duration) {
	if every <= 0 {
		every = time.Minute
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		rctx, cancel := context.WithTimeout(ctx, claimTimeout)
		res, err := reconciler.Reconcile(rctx)
		cancel()
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Error("reconcile", "err", err)
		} else if res.StaleRecovered > 0 || res.ReadyMarkedFailed > 0 || res.DeleteRequeued > 0 {
			log.Info("reconcile",
				"stale_recovered", res.StaleRecovered,
				"ready_marked_failed", res.ReadyMarkedFailed,
				"delete_requeued", res.DeleteRequeued,
			)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func publishQueueGauges(ctx context.Context, log logger, db *postgres.Store) {
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	sample := func() {
		gctx, cancel := context.WithTimeout(ctx, claimTimeout)
		defer cancel()
		if err := publishQueueGaugesOnce(gctx, db); err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			log.Error("queue gauges", "err", err)
		}
	}
	sample()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			sample()
		}
	}
}

func publishQueueGaugesOnce(ctx context.Context, db *postgres.Store) error {
	rows, err := db.IngestionQueueDepth(ctx)
	if err != nil {
		return err
	}
	depths := map[string]float64{
		"queued": 0, "retrying": 0, "running": 0, "succeeded": 0, "dead": 0,
	}
	for _, row := range rows {
		if _, ok := depths[row.Status]; ok {
			depths[row.Status] = float64(row.Depth)
		}
	}
	for status, n := range depths {
		observability.DefaultMetrics.SetQueueDepth(status, n)
	}
	age, err := db.OldestQueuedJobAgeSeconds(ctx)
	if err != nil {
		return err
	}
	observability.DefaultMetrics.SetQueueOldestAge(age)
	return nil
}
