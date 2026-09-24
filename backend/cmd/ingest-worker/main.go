package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/config"
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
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
	workerID := cfg.WorkerID
	if workerID == "" {
		workerID = "ingest-worker"
	}
	log.Info("starting ingest worker", "worker_id", workerID, "config", cfg.Redacted())

	openCtx, openCancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := postgres.OpenPool(openCtx, cfg.DatabaseURL)
	openCancel()
	if err != nil {
		log.Error("database pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	db := postgres.NewStore(pool)
	svc := jobs.NewService(db)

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
			Version:       cfg.ChunkerVersion,
			TargetTokens:  cfg.ChunkTargetTokens,
			MaxTokens:     cfg.ChunkMaxTokens,
			OverlapTokens: cfg.ChunkOverlapTokens,
		},
		EmbedConcurrency: cfg.IngestEmbedConcurrency,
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
		StuckDeletingAfter: cfg.ReconcileStuckDeletingAfter,
		Log:                log,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Info("shutdown signal", "signal", sig.String())
		cancel()
	}()

	log.Info("worker loop running")
	runLoop(ctx, log, svc, pipe, reconciler, workerID, cfg.ReconcileEvery)
	log.Info("shutdown complete")
}

type logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
}

func runLoop(ctx context.Context, log logger, svc *jobs.Service, pipe *ingestion.Pipeline, reconciler *ingestion.Reconciler, workerID string, reconcileEvery time.Duration) {
	lastReconcile := time.Time{}

	for {
		if ctx.Err() != nil {
			return
		}

		if time.Since(lastReconcile) >= reconcileEvery {
			rctx, rcancel := context.WithTimeout(ctx, claimTimeout)
			res, err := reconciler.Reconcile(rctx)
			rcancel()
			lastReconcile = time.Now()
			if err != nil && !errors.Is(err, context.Canceled) {
				log.Error("reconcile", "err", err)
			} else if res.StaleRecovered > 0 || res.ReadyMarkedFailed > 0 || res.DeleteRequeued > 0 {
				log.Info("reconcile",
					"stale_recovered", res.StaleRecovered,
					"ready_marked_failed", res.ReadyMarkedFailed,
					"delete_requeued", res.DeleteRequeued,
				)
			}
		}

		claimCtx, claimCancel := context.WithTimeout(ctx, claimTimeout)
		job, err := svc.Claim(claimCtx, workerID, claimLease)
		claimCancel()
		if err != nil {
			if !errors.Is(err, store.ErrNotFound) && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				log.Error("claim job", "err", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(idlePoll):
			}
			continue
		}

		log.Info("claimed job", "job_id", job.ID, "org_id", job.OrgID, "document_id", job.DocumentID, "operation", job.Operation)

		jobCtx, jobCancel := context.WithTimeout(ctx, jobTimeout)
		var procErr error
		switch job.Operation {
		case "index":
			procErr = pipe.ProcessIndex(jobCtx, job, workerID)
		case "delete":
			procErr = pipe.ProcessDelete(jobCtx, job, workerID)
		default:
			procErr = providers.NewError(providers.KindInvalidRequest, "unknown job operation")
		}
		jobCancel()

		if procErr != nil {
			failCtx, failCancel := context.WithTimeout(context.Background(), claimTimeout)
			var failErr error
			if ingestion.IsPermanent(procErr) {
				failErr = svc.FailPermanent(failCtx, job, workerID, procErr)
			} else {
				failErr = svc.Fail(failCtx, job, workerID, procErr)
			}
			failCancel()
			if failErr != nil {
				log.Error("fail job", "err", failErr, "job_id", job.ID, "proc_err", procErr.Error())
			} else {
				log.Error("job failed", "job_id", job.ID, "permanent", ingestion.IsPermanent(procErr), "err", procErr.Error())
			}
			continue
		}

		completeCtx, completeCancel := context.WithTimeout(ctx, claimTimeout)
		err = svc.Complete(completeCtx, job.ID, workerID)
		completeCancel()
		if err != nil {
			log.Error("complete job", "err", err, "job_id", job.ID)
		} else {
			log.Info("completed job", "job_id", job.ID, "operation", job.Operation)
		}
	}
}
