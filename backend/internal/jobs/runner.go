package jobs

import (
	"context"
	"errors"
	"time"
)

const (
	defaultLease      = time.Minute
	defaultIdlePoll   = 5 * time.Second
	defaultClaimWait  = 15 * time.Second
	defaultJobTimeout = 10 * time.Minute
)

// Processor runs one claimed job. The ingest pipeline is one processor.
type Processor interface {
	Process(ctx context.Context, job Job, workerID string) error
}

type permanentError interface {
	Permanent() bool
}

// Logger records claim and failure lines. Job bodies are not logged.
type Logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
}

// Runner owns the worker loop:
// claim -> process -> complete/fail.
type Runner struct {
	jobs        *Service
	processor   Processor
	workerID    string
	lease       time.Duration
	idlePoll    time.Duration
	claimWait   time.Duration
	jobTimeout  time.Duration
	isPermanent func(error) bool
	log         Logger
}

type RunnerConfig struct {
	Service     *Service
	Processor   Processor
	WorkerID    string
	Lease       time.Duration
	IdlePoll    time.Duration
	ClaimWait   time.Duration
	JobTimeout  time.Duration
	IsPermanent func(error) bool
	Log         Logger
}

func NewRunner(cfg RunnerConfig) (*Runner, error) {
	if cfg.Service == nil || cfg.Processor == nil {
		return nil, errors.New("job runner requires a service and a processor")
	}
	if cfg.WorkerID == "" {
		return nil, errors.New("job runner requires a worker id")
	}
	if cfg.Lease <= 0 {
		cfg.Lease = defaultLease
	}
	if cfg.IdlePoll <= 0 {
		cfg.IdlePoll = defaultIdlePoll
	}
	if cfg.ClaimWait <= 0 {
		cfg.ClaimWait = defaultClaimWait
	}
	if cfg.JobTimeout <= 0 {
		cfg.JobTimeout = defaultJobTimeout
	}
	return &Runner{
		jobs:        cfg.Service,
		processor:   cfg.Processor,
		workerID:    cfg.WorkerID,
		lease:       cfg.Lease,
		idlePoll:    cfg.IdlePoll,
		claimWait:   cfg.ClaimWait,
		jobTimeout:  cfg.JobTimeout,
		isPermanent: cfg.IsPermanent,
		log:         cfg.Log,
	}, nil
}

// Run keeps looking for work until the worker is stopped.
func (r *Runner) Run(ctx context.Context) error {
	for {
		// Stop when the application is shutting down.
		if ctx.Err() != nil {
			return nil
		}

		// Don't wait forever if the database/queue is unavailable.
		claimCtx, claimCancel := context.WithTimeout(ctx, r.claimWait)
		job, err := r.jobs.Claim(claimCtx, r.workerID, r.lease)
		claimCancel()
		if err != nil {
			// Context cancellation means the application is shutting down.
			if ctx.Err() != nil {
				return nil
			}
			// An empty queue or claim timeout is normal, other errors are worth logging.
			if !errors.Is(err, ErrJobNotFound) && !errors.Is(err, context.DeadlineExceeded) {
				r.error("claim job", "err", sanitizeError(err))
			}
			// Avoid hammering the database when there is no work.
			if !r.wait(ctx) {
				return nil
			}
			continue
		}

		//
		r.info("claimed job",
			"job_id", job.ID,
			"org_id", job.OrgID,
			"document_id", job.DocumentID,
			"operation", job.Operation,
		)

		// Give the processor its own timeout so one stuck job can't run forever.
		jobCtx, jobCancel := context.WithTimeout(ctx, r.jobTimeout)
		procErr := r.processor.Process(jobCtx, job, r.workerID)
		jobCancel()

		// Finalization gets its own context so we can still update the job
		// even if the main worker context was canceled during processing.
		finCtx, finCancel := context.WithTimeout(context.WithoutCancel(ctx), r.claimWait)
		if procErr != nil {
			r.fail(finCtx, &job, procErr)
			finCancel()
			continue
		}
		// Processing succeeded, so mark the job as completed in the database.
		if err := r.jobs.Complete(finCtx, job.ID, r.workerID); err != nil {
			r.error("complete job", "err", sanitizeError(err), "job_id", job.ID)
		} else {
			r.info("completed job", "job_id", job.ID, "operation", job.Operation)
		}
		finCancel()
	}
}

func (r *Runner) fail(ctx context.Context, job *Job, procErr error) {
	var err error
	permanent := r.permanent(procErr)

	// Permanent errors go directly to dead-letter; other errors can retry.
	if permanent {
		err = r.jobs.FailPermanent(ctx, job, r.workerID, procErr)
	} else {
		err = r.jobs.Fail(ctx, job, r.workerID, procErr)
	}
	if err != nil {
		r.error("fail job", "err", sanitizeError(err), "job_id", job.ID, "proc_err", sanitizeError(procErr))
		return
	}
	r.error("job failed", "job_id", job.ID, "permanent", permanent, "err", sanitizeError(procErr))
}

func (r *Runner) permanent(err error) bool {
	// Allow the caller to provide custom rules for classifying errors.
	if r.isPermanent != nil && r.isPermanent(err) {
		return true
	}
	var pe permanentError
	return errors.As(err, &pe) && pe.Permanent()
}

func (r *Runner) wait(ctx context.Context) bool {
	timer := time.NewTimer(r.idlePoll)
	defer timer.Stop()
	// Wait for either the poll interval or shutdown, whichever happens first.
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (r *Runner) info(msg string, args ...any) {
	if r.log != nil {
		r.log.Info(msg, args...)
	}
}

func (r *Runner) error(msg string, args ...any) {
	if r.log != nil {
		r.log.Error(msg, args...)
	}
}
