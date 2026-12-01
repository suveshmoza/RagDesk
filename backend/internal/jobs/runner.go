package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/observability"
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
// claim -> process -> complete/fail/release.
type Runner struct {
	jobs        *Service
	processor   Processor
	workerID    string
	lease       time.Duration
	idlePoll    time.Duration
	claimWait   time.Duration
	jobTimeout  time.Duration
	waker       Waker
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
	Waker       Waker // optional LISTEN/NOTIFY; IdlePoll remains the reconnect fallback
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
		waker:       cfg.Waker,
		isPermanent: cfg.IsPermanent,
		log:         cfg.Log,
	}, nil
}

// Run keeps looking for work until the worker is stopped.
func (r *Runner) Run(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			return nil
		}

		claimCtx, claimCancel := context.WithTimeout(ctx, r.claimWait)
		job, err := r.jobs.Claim(claimCtx, r.workerID, r.lease)
		claimCancel()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if !errors.Is(err, ErrJobNotFound) && !errors.Is(err, context.DeadlineExceeded) {
				r.error("claim job", "err", sanitizeError(err))
			}
			if !r.wait(ctx) {
				return nil
			}
			continue
		}

		r.info("claimed job",
			"job_id", job.ID,
			"org_id", job.OrgID,
			"document_id", job.DocumentID,
			"operation", job.Operation,
		)

		jobCtx, jobCancel := context.WithTimeout(ctx, r.jobTimeout)
		procErr := r.process(jobCtx, job)
		jobCancel()

		finCtx, finCancel := context.WithTimeout(context.WithoutCancel(ctx), r.claimWait)
		switch {
		case procErr == nil:
			if err := r.jobs.Complete(finCtx, job.ID, r.workerID); err != nil {
				r.error("complete job", "err", sanitizeError(err), "job_id", job.ID)
			} else {
				r.info("completed job", "job_id", job.ID, "operation", job.Operation)
			}
		case shouldRelease(procErr, ctx):
			if err := r.jobs.Release(finCtx, job.ID, r.workerID); err != nil && !errors.Is(err, ErrJobNotFound) {
				r.error("release job", "err", sanitizeError(err), "job_id", job.ID)
			} else {
				r.info("released job", "job_id", job.ID, "reason", sanitizeError(procErr))
			}
		default:
			r.fail(finCtx, &job, procErr)
		}
		finCancel()
	}
}

func (r *Runner) process(ctx context.Context, job Job) (err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = fmt.Errorf("panic: %v", rec)
		}
	}()
	ctx = observability.ExtractTraceparent(ctx, job.Traceparent)
	ctx, span := observability.Start(ctx, "ingest.job",
		observability.AttrJobID.String(job.ID.String()),
		observability.AttrOrgID.String(job.OrgID.String()),
		observability.AttrOperation.String(string(job.Operation)),
	)
	defer func() { observability.End(span, err) }()
	return r.processor.Process(ctx, job, r.workerID)
}

func shouldRelease(procErr error, runCtx context.Context) bool {
	if errors.Is(procErr, ErrLeaseLost) {
		return true
	}
	if runCtx.Err() != nil {
		return true
	}
	if errors.Is(procErr, context.Canceled) && !errors.Is(procErr, context.DeadlineExceeded) {
		return true
	}
	return false
}

func (r *Runner) fail(ctx context.Context, job *Job, procErr error) {
	var err error
	permanent := r.permanent(procErr)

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
	if r.isPermanent != nil && r.isPermanent(err) {
		return true
	}
	var pe permanentError
	return errors.As(err, &pe) && pe.Permanent()
}

func (r *Runner) wait(ctx context.Context) bool {
	if r.waker != nil {
		wakeCtx, cancel := context.WithTimeout(ctx, r.idlePoll)
		_ = r.waker.Wait(wakeCtx)
		cancel()
		return ctx.Err() == nil
	}
	timer := time.NewTimer(r.idlePoll)
	defer timer.Stop()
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
