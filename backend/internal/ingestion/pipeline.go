package ingestion

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/document"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/jobs"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
	"golang.org/x/sync/errgroup"
)

const (
	StageNormalize   = "normalize"
	StageChunk       = "chunk"
	StageStageChunks = "stage_chunks"
	StageEmbed       = "embed"
	StageUpsert      = "upsert"
	StageFinalize    = "finalize"
)

// Pipeline runs idempotent index/delete jobs against Postgres + embed + vector store.
type Pipeline struct {
	db               PipelineDB
	jobs             *jobs.Service
	emb              embedding.Client
	vec              vector.Store
	chunkCfg         ChunkConfig
	embedConcurrency int
	lease            time.Duration
	log              *slog.Logger

	// AfterStage is optional test hook; non-nil error aborts after named stage.
	AfterStage func(stage string) error
}

// Config wires pipeline dependencies.
type Config struct {
	DB               PipelineDB
	Jobs             *jobs.Service
	Embed            embedding.Client
	Vector           vector.Store
	Chunk            ChunkConfig
	EmbedConcurrency int
	Lease            time.Duration
	Log              *slog.Logger
	AfterStage       func(stage string) error
}

func NewPipeline(cfg Config) (*Pipeline, error) {
	if cfg.DB == nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "pipeline db is required")
	}
	if cfg.Jobs == nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "pipeline jobs service is required")
	}
	if cfg.Embed == nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "pipeline embedding client is required")
	}
	if cfg.Vector == nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "pipeline vector store is required")
	}
	chunk := applyChunkDefaults(cfg.Chunk)
	conc := cfg.EmbedConcurrency
	if conc <= 0 {
		conc = 2
	}
	lease := cfg.Lease
	if lease <= 0 {
		lease = time.Minute
	}
	return &Pipeline{
		db:               cfg.DB,
		jobs:             cfg.Jobs,
		emb:              cfg.Embed,
		vec:              cfg.Vector,
		chunkCfg:         chunk,
		embedConcurrency: conc,
		lease:            lease,
		log:              cfg.Log,
		AfterStage:       cfg.AfterStage,
	}, nil
}

// ProcessIndex normalizes, chunks, embeds, upserts, and marks the document ready.
func (p *Pipeline) ProcessIndex(ctx context.Context, job *jobs.Job, workerID string) error {
	if job == nil {
		return providers.NewError(providers.KindInvalidRequest, "job is required")
	}
	totalStart := time.Now()
	var result string
	defer func() {
		if result == "" {
			result = "error"
		}
		p.jobResult(job, result)
		elapsed := time.Since(totalStart)
		p.stageDuration(ctx, job, "total", elapsed)
		observability.DefaultMetrics.ObserveIngestion(string(job.Operation), result, elapsed)
	}()

	ctx, stopRenew := p.startLeaseRenew(ctx, job.ID, workerID)
	defer stopRenew()

	doc, err := p.db.GetDocument(ctx, job.OrgID, job.DocumentID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			result = "permanent"
			return permanentError{err: fmt.Errorf("document not found")}
		}
		result = "error"
		return err
	}

	if doc.Status != string(document.StatusIndexing) {
		if err := p.db.UpdateDocumentStatus(ctx, job.OrgID, job.DocumentID, string(document.StatusIndexing), string(document.StatusPending), string(document.StatusFailed), string(document.StatusReady)); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				result = "permanent"
				return permanentError{err: fmt.Errorf("document status changed; index obsolete")}
			}
			result = "error"
			return err
		}
	}

	st := p.stages(job)
	canonical, err := observability.Run(ctx, st, StageNormalize, func(context.Context) (string, error) {
		return Normalize(doc.RawContent)
	})
	if err != nil {
		_ = p.db.UpdateDocumentStatus(ctx, job.OrgID, job.DocumentID, string(document.StatusFailed), string(document.StatusIndexing))
		result = "permanent"
		return permanentError{err: err}
	}
	if err := p.afterStage(StageNormalize); err != nil {
		result = classifyResult(err)
		return err
	}
	if err := ctxErr(ctx); err != nil {
		result = classifyResult(err)
		return err
	}

	specs, err := observability.Run(ctx, st, StageChunk, func(context.Context) ([]ChunkSpec, error) {
		return Chunk(canonical, p.chunkCfg)
	})
	if err != nil {
		_ = p.db.UpdateDocumentStatus(ctx, job.OrgID, job.DocumentID, string(document.StatusFailed), string(document.StatusIndexing))
		result = "permanent"
		return permanentError{err: err}
	}
	if err := p.afterStage(StageChunk); err != nil {
		result = classifyResult(err)
		return err
	}

	chunks, err := observability.Run(ctx, st, StageStageChunks, func(c context.Context) ([]ChunkRow, error) {
		return p.stageChunks(c, doc, specs)
	})
	if err := p.finishStage(StageStageChunks, err); err != nil {
		result = classifyResult(err)
		return err
	}
	if err := ctxErr(ctx); err != nil {
		result = classifyResult(err)
		return err
	}

	vectors, err := observability.Run(ctx, st, StageEmbed, func(c context.Context) ([][]float32, error) {
		return p.embedChunks(c, chunks)
	})
	if err := p.finishStage(StageEmbed, err); err != nil {
		if lease := ctxErr(ctx); lease != nil {
			result = classifyResult(lease)
			return lease
		}
		if IsPermanent(err) {
			_ = p.db.UpdateDocumentStatus(ctx, job.OrgID, job.DocumentID, string(document.StatusFailed), string(document.StatusIndexing))
		}
		result = classifyResult(err)
		return err
	}

	err = observability.RunVoid(ctx, st, StageUpsert, func(c context.Context) error {
		return p.upsertVectors(c, doc, chunks, vectors)
	})
	if err := p.finishStage(StageUpsert, err); err != nil {
		if lease := ctxErr(ctx); lease != nil {
			result = classifyResult(lease)
			return lease
		}
		if IsPermanent(err) {
			_ = p.db.UpdateDocumentStatus(ctx, job.OrgID, job.DocumentID, string(document.StatusFailed), string(document.StatusIndexing))
		}
		result = classifyResult(err)
		return err
	}

	err = observability.RunVoid(ctx, st, StageFinalize, func(c context.Context) error {
		if err := p.db.MarkChunksIndexedByDocument(c, job.OrgID, job.DocumentID); err != nil {
			return err
		}
		if err := p.db.UpdateDocumentStatus(c, job.OrgID, job.DocumentID, string(document.StatusReady), string(document.StatusIndexing)); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return permanentError{err: fmt.Errorf("document status changed; index obsolete")}
			}
			return err
		}
		return nil
	})
	if err := p.finishStage(StageFinalize, err); err != nil {
		result = classifyResult(err)
		return err
	}

	result = "success"
	return nil
}

// ProcessDelete removes vectors then the document row (chunks CASCADE).
// Missing document is a successful no-op.
func (p *Pipeline) ProcessDelete(ctx context.Context, job *jobs.Job, workerID string) error {
	if job == nil {
		return providers.NewError(providers.KindInvalidRequest, "job is required")
	}
	totalStart := time.Now()
	var result string
	defer func() {
		if result == "" {
			result = "error"
		}
		p.jobResult(job, result)
		elapsed := time.Since(totalStart)
		p.stageDuration(ctx, job, "total", elapsed)
		observability.DefaultMetrics.ObserveIngestion(string(job.Operation), result, elapsed)
	}()

	ctx, stopRenew := p.startLeaseRenew(ctx, job.ID, workerID)
	defer stopRenew()

	_, err := p.db.GetDocument(ctx, job.OrgID, job.DocumentID)
	if errors.Is(err, store.ErrNotFound) {
		result = "success"
		return nil
	}
	if err != nil {
		result = "error"
		return err
	}

	chunks, err := p.db.ListChunksByDocument(ctx, job.OrgID, job.DocumentID)
	if err != nil {
		result = "error"
		return err
	}
	if len(chunks) > 0 {
		ids := make([]uuid.UUID, len(chunks))
		for i, c := range chunks {
			ids[i] = c.ID
		}
		delCtx, endStage := p.beginStage(ctx, job, "delete_vectors")
		err = p.vec.Delete(delCtx, job.OrgID, ids)
		endStage()
		if err != nil {
			result = classifyResult(err)
			return err
		}
	}

	if err := p.db.DeleteDocument(ctx, job.OrgID, job.DocumentID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			result = "success"
			return nil
		}
		result = "error"
		return err
	}
	result = "success"
	return nil
}

func (p *Pipeline) stageChunks(ctx context.Context, doc Document, specs []ChunkSpec) ([]ChunkRow, error) {
	info := p.emb.ModelInfo()

	existing, err := p.db.ListChunksByDocument(ctx, doc.OrgID, doc.ID)
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		ids := make([]uuid.UUID, len(existing))
		for i, c := range existing {
			ids[i] = c.ID
		}
		// Best-effort delete from vector store before relational replace (memory store needs this;
		// pgvector CASCADE also clears on chunk delete).
		_ = p.vec.Delete(ctx, doc.OrgID, ids)
	}

	rows := make([]NewChunk, len(specs))
	for i, spec := range specs {
		rows[i] = NewChunk{
			ID: DeterministicChunkID(doc.OrgID, doc.ID, p.chunkCfg.Version, spec.ContentHash, spec.Index),
			OrgID:             doc.OrgID,
			DocumentID:        doc.ID,
			VectorID:          VectorID(doc.OrgID, doc.ID, doc.Version, spec.Index),
			Content:           spec.Content,
			ContentHash:       spec.ContentHash,
			TokenCount:        spec.TokenCount,
			HeadingPath:       spec.HeadingPath,
			ChunkIndex:        spec.Index,
			ChunkerVersion:    p.chunkCfg.Version,
			EmbeddingProvider: info.Provider,
			EmbeddingModel:    info.Model,
		}
	}

	err = p.db.InTx(ctx, func(tx PipelineDB) error {
		if err := tx.DeleteChunksByDocument(ctx, doc.OrgID, doc.ID); err != nil {
			return err
		}
		return tx.InsertChunks(ctx, rows)
	})
	if err != nil {
		return nil, err
	}
	return p.db.ListChunksByDocument(ctx, doc.OrgID, doc.ID)
}

func (p *Pipeline) embedChunks(ctx context.Context, chunks []ChunkRow) ([][]float32, error) {
	if len(chunks) == 0 {
		return nil, permanentError{err: ErrEmptyContent}
	}
	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = c.Content
	}

	maxBatch := p.emb.ModelInfo().MaxBatch
	if maxBatch <= 0 {
		maxBatch = 8
	}
	out := make([][]float32, len(texts))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(p.embedConcurrency)

	var mu sync.Mutex
	for start := 0; start < len(texts); start += maxBatch {
		start := start
		end := start + maxBatch
		if end > len(texts) {
			end = len(texts)
		}
		g.Go(func() error {
			vecs, err := providers.Retry(gctx, 4, []time.Duration{5 * time.Second, 15 * time.Second, 45 * time.Second}, func() ([][]float32, error) {
				return p.emb.Embed(gctx, texts[start:end])
			})
			if err != nil {
				return err
			}
			if len(vecs) != end-start {
				return providers.NewError(providers.KindUnavailable, "embedding batch size mismatch")
			}
			mu.Lock()
			copy(out[start:end], vecs)
			mu.Unlock()
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}

func (p *Pipeline) upsertVectors(ctx context.Context, doc Document, chunks []ChunkRow, vectors [][]float32) error {
	if len(chunks) != len(vectors) {
		return providers.NewError(providers.KindInvalidRequest, "chunk/vector length mismatch")
	}
	info := p.emb.ModelInfo()
	recs := make([]vector.Record, len(chunks))
	for i, c := range chunks {
		recs[i] = vector.Record{
			ID:     c.ID,
			Vector: vectors[i],
			Metadata: vector.Metadata{
				ChunkID:         c.ID,
				DocumentID:      doc.ID,
				OrgID:           doc.OrgID,
				HeadingPath:     c.HeadingPath,
				DocumentVersion: doc.Version,
				ChunkerVersion:  c.ChunkerVersion,
				EmbeddingModel:  info.Model,
			},
		}
	}
	return p.vec.Upsert(ctx, recs)
}

// startLeaseRenew returns a job context cancelled when the lease is lost, and a stop func.
func (p *Pipeline) startLeaseRenew(ctx context.Context, jobID uuid.UUID, workerID string) (context.Context, func()) {
	if p.jobs == nil || workerID == "" {
		return ctx, func() {}
	}
	jobCtx, cancelJob := context.WithCancelCause(ctx)
	renewCtx, cancelRenew := context.WithCancel(jobCtx)
	go func() {
		ticker := time.NewTicker(p.lease / 2)
		defer ticker.Stop()
		for {
			select {
			case <-renewCtx.Done():
				return
			case <-ticker.C:
				rctx, rcancel := context.WithTimeout(context.Background(), 10*time.Second)
				err := p.jobs.Renew(rctx, jobID, workerID, p.lease)
				rcancel()
				if err == nil {
					continue
				}
				if errors.Is(err, jobs.ErrJobNotFound) || errors.Is(err, store.ErrNotFound) {
					if p.log != nil {
						p.log.Warn("lease lost; cancelling job", "job_id", jobID, "err", err)
					}
					cancelJob(jobs.ErrLeaseLost)
					return
				}
				if p.log != nil {
					p.log.Warn("lease renew failed", "job_id", jobID, "err", err)
				}
			}
		}
	}()
	return jobCtx, func() {
		cancelRenew()
		cancelJob(nil)
	}
}

func (p *Pipeline) afterStage(stage string) error {
	if p.AfterStage == nil {
		return nil
	}
	return p.AfterStage(stage)
}

func (p *Pipeline) stages(job *jobs.Job) observability.Stages {
	return observability.Stages{
		Prefix: "ingest",
		Log:    p.log,
		Observe: func(ctx context.Context, name string, d time.Duration) {
			p.stageDuration(ctx, job, name, d)
		},
		MetricsObserve: func(name string, d time.Duration) {
			if job != nil {
				observability.DefaultMetrics.ObserveIngestionStage(string(job.Operation), name, d)
			}
		},
	}
}

// finishStage runs the optional AfterStage hook after a successful stage, or returns stageErr.
func (p *Pipeline) finishStage(stage string, stageErr error) error {
	if stageErr != nil {
		return stageErr
	}
	return p.afterStage(stage)
}

func ctxErr(ctx context.Context) error {
	if err := ctx.Err(); err == nil {
		return nil
	}
	if cause := context.Cause(ctx); errors.Is(cause, jobs.ErrLeaseLost) {
		return jobs.ErrLeaseLost
	}
	return context.Cause(ctx)
}

func (p *Pipeline) beginStage(ctx context.Context, job *jobs.Job, stage string) (context.Context, func()) {
	ctx, span := observability.Start(ctx, "ingest."+stage, observability.AttrStage.String(stage))
	start := time.Now()
	return ctx, func() {
		elapsed := time.Since(start)
		p.stageDuration(ctx, job, stage, elapsed)
		if job != nil {
			observability.DefaultMetrics.ObserveIngestionStage(string(job.Operation), stage, elapsed)
		}
		span.End()
	}
}

func (p *Pipeline) stageDuration(ctx context.Context, job *jobs.Job, stage string, d time.Duration) {
	if p.log == nil {
		return
	}
	args := []any{
		"stage", stage,
		"duration_seconds", d.Seconds(),
	}
	if job != nil {
		args = append(args, "job_id", job.ID.String(), "org_id", job.OrgID.String())
	}
	p.log.InfoContext(ctx, "ingest_stage_duration_seconds", args...)
}

func (p *Pipeline) jobResult(job *jobs.Job, result string) {
	if p.log == nil || result == "" {
		return
	}
	args := []any{"result", result}
	if job != nil {
		args = append(args, "job_id", job.ID.String(), "org_id", job.OrgID.String(), "operation", job.Operation)
	}
	p.log.Info("ingest_jobs_total", args...)
}

type permanentError struct {
	err error
}

func (e permanentError) Error() string {
	if e.err == nil {
		return "permanent ingest error"
	}
	return e.err.Error()
}

func (e permanentError) Unwrap() error { return e.err }

// IsPermanent reports whether the pipeline error should dead-letter the job.
func IsPermanent(err error) bool {
	if err == nil {
		return false
	}
	var pe permanentError
	if errors.As(err, &pe) {
		return true
	}
	if errors.Is(err, ErrEmptyContent) {
		return true
	}
	if errors.Is(err, store.ErrNotFound) {
		return true
	}
	switch providers.KindOf(err) {
	case providers.KindAuth, providers.KindInvalidRequest, providers.KindNotFound:
		return true
	default:
		return false
	}
}

func classifyResult(err error) string {
	if err == nil {
		return "success"
	}
	if IsPermanent(err) {
		return "permanent"
	}
	return "error"
}
