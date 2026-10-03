package config

import (
	"fmt"
	"strings"
	"time"
)

type Ingest struct {
	WorkerID                    string
	ChunkerVersion              string
	ChunkTargetTokens           int
	ChunkMaxTokens              int
	ChunkOverlapTokens          int
	EmbedConcurrency            int
	ReconcileEvery              time.Duration
	ReconcileStuckDeletingAfter time.Duration
}

func loadIngest() Ingest {
	return Ingest{
		WorkerID:                    getenv("WORKER_ID", ""),
		ChunkerVersion:              getenv("CHUNKER_VERSION", "heading-v1"),
		ChunkTargetTokens:           getenvInt("CHUNK_TARGET_TOKENS", 512),
		ChunkMaxTokens:              getenvInt("CHUNK_MAX_TOKENS", 768),
		ChunkOverlapTokens:          getenvInt("CHUNK_OVERLAP_TOKENS", 50),
		EmbedConcurrency:            getenvInt("INGEST_EMBED_CONCURRENCY", 2),
		ReconcileEvery:              time.Duration(getenvInt("RECONCILE_EVERY_SEC", 30)) * time.Second,
		ReconcileStuckDeletingAfter: time.Duration(getenvInt("RECONCILE_STUCK_DELETING_MIN", 10)) * time.Minute,
	}
}

func (i Ingest) Validate() error {
	if strings.TrimSpace(i.ChunkerVersion) == "" {
		return fmt.Errorf("CHUNKER_VERSION must not be empty")
	}
	if i.ChunkTargetTokens <= 0 {
		return fmt.Errorf("CHUNK_TARGET_TOKENS must be positive")
	}
	if i.ChunkMaxTokens <= 0 {
		return fmt.Errorf("CHUNK_MAX_TOKENS must be positive")
	}
	if i.ChunkOverlapTokens < 0 {
		return fmt.Errorf("CHUNK_OVERLAP_TOKENS must be >= 0")
	}
	if i.EmbedConcurrency <= 0 {
		return fmt.Errorf("INGEST_EMBED_CONCURRENCY must be positive")
	}
	if i.ReconcileEvery <= 0 {
		return fmt.Errorf("RECONCILE_EVERY_SEC must be positive")
	}
	if i.ReconcileStuckDeletingAfter <= 0 {
		return fmt.Errorf("RECONCILE_STUCK_DELETING_MIN must be positive")
	}
	return nil
}
