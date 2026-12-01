package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
	"github.com/suveshmoza/ragdesk/backend/internal/wiring"
)

const (
	claimLease   = time.Minute
	idlePoll     = 2 * time.Second
	claimTimeout = 15 * time.Second
	jobTimeout   = 10 * time.Minute
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		os.Stderr.WriteString("config error: " + err.Error() + "\n")
		os.Exit(1)
	}

	log := observability.NewLogger(cfg.LogLevel)
	workerID := cfg.Ingest.WorkerID
	if workerID == "" {
		workerID = "ingest-worker"
	}
	log.Info("starting ingest worker", "worker_id", workerID, "config", cfg.Redacted())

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

	openCtx, openCancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := postgres.OpenPool(openCtx, cfg.Database.URL)
	openCancel()
	if err != nil {
		log.Error("database pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	db := postgres.NewStore(pool)
	svc := db.Jobs()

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

	pipe, err := ingestion.NewPipeline(ingestion.Config{
		DB:     db,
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
		log.Error("pipeline", "err", err)
		os.Exit(1)
	}

	reconciler := ingestion.NewReconciler(ingestion.ReconcileConfig{
		DB:                 db,
		Jobs:               svc,
		StuckDeletingAfter: cfg.Ingest.ReconcileStuckDeletingAfter,
		Log:                log,
	})

	runner, err := jobs.NewRunner(jobs.RunnerConfig{
		Service:     svc,
		Processor:   pipelineProcessor{pipe: pipe},
		WorkerID:    workerID,
		Lease:       claimLease,
		IdlePoll:    idlePoll,
		ClaimWait:   claimTimeout,
		JobTimeout:  jobTimeout,
		IsPermanent: ingestion.IsPermanent,
		Log:         log,
	})
	if err != nil {
		log.Error("job runner", "err", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	metricsSrv := observability.NewMetricsServer(cfg.Observability.MetricsAddr)
	go func() {
		log.Info("metrics listen", "addr", cfg.Observability.MetricsAddr)
		if err := metricsSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("metrics server", "err", err)
		}
	}()
	go publishQueueGauges(ctx, log, db)
	go runReconcile(ctx, log, reconciler, cfg.Ingest.ReconcileEvery)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Info("shutdown signal", "signal", sig.String())
		cancel()
	}()

	log.Info("worker loop running")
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
}

type logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
}

type pipelineProcessor struct {
	pipe *ingestion.Pipeline
}

func (p pipelineProcessor) Process(ctx context.Context, job jobs.Job, workerID string) error {
	switch job.Operation {
	case jobs.OperationIndex:
		return p.pipe.ProcessIndex(ctx, &job, workerID)
	case jobs.OperationDelete:
		return p.pipe.ProcessDelete(ctx, &job, workerID)
	default:
		return providers.NewError(providers.KindInvalidRequest, "unknown job operation")
	}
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
