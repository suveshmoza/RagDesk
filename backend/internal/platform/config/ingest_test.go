package config

import (
	"testing"
	"time"
)

func validIngest() Ingest {
	return Ingest{
		WorkerID:                    "worker-1",
		ChunkerVersion:              "heading-v1",
		ChunkTargetTokens:           512,
		ChunkMaxTokens:              768,
		ChunkOverlapTokens:          50,
		EmbedConcurrency:            2,
		ReconcileEvery:              30 * time.Second,
		ReconcileStuckDeletingAfter: 10 * time.Minute,
	}
}

func TestIngest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Ingest)
		wantErr bool
	}{
		{
			name:    "valid config",
			modify:  func(i *Ingest) {},
			wantErr: false,
		},
		{
			name: "empty chunker version",
			modify: func(i *Ingest) {
				i.ChunkerVersion = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace chunker version",
			modify: func(i *Ingest) {
				i.ChunkerVersion = "   "
			},
			wantErr: true,
		},
		{
			name: "zero chunk target tokens",
			modify: func(i *Ingest) {
				i.ChunkTargetTokens = 0
			},
			wantErr: true,
		},
		{
			name: "negative chunk target tokens",
			modify: func(i *Ingest) {
				i.ChunkTargetTokens = -1
			},
			wantErr: true,
		},
		{
			name: "zero chunk max tokens",
			modify: func(i *Ingest) {
				i.ChunkMaxTokens = 0
			},
			wantErr: true,
		},
		{
			name: "negative chunk max tokens",
			modify: func(i *Ingest) {
				i.ChunkMaxTokens = -1
			},
			wantErr: true,
		},
		{
			name: "zero chunk overlap is valid",
			modify: func(i *Ingest) {
				i.ChunkOverlapTokens = 0
			},
			wantErr: false,
		},
		{
			name: "negative chunk overlap",
			modify: func(i *Ingest) {
				i.ChunkOverlapTokens = -1
			},
			wantErr: true,
		},
		{
			name: "zero embed concurrency",
			modify: func(i *Ingest) {
				i.EmbedConcurrency = 0
			},
			wantErr: true,
		},
		{
			name: "negative embed concurrency",
			modify: func(i *Ingest) {
				i.EmbedConcurrency = -1
			},
			wantErr: true,
		},
		{
			name: "zero reconcile interval",
			modify: func(i *Ingest) {
				i.ReconcileEvery = 0
			},
			wantErr: true,
		},
		{
			name: "negative reconcile interval",
			modify: func(i *Ingest) {
				i.ReconcileEvery = -time.Second
			},
			wantErr: true,
		},
		{
			name: "zero stuck deletion duration",
			modify: func(i *Ingest) {
				i.ReconcileStuckDeletingAfter = 0
			},
			wantErr: true,
		},
		{
			name: "negative stuck deletion duration",
			modify: func(i *Ingest) {
				i.ReconcileStuckDeletingAfter = -time.Minute
			},
			wantErr: true,
		},
		{
			name: "empty worker id is valid",
			modify: func(i *Ingest) {
				i.WorkerID = ""
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validIngest()
			tt.modify(&cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadIngest_Defaults(t *testing.T) {
	t.Setenv("WORKER_ID", "")
	t.Setenv("CHUNKER_VERSION", "")
	t.Setenv("CHUNK_TARGET_TOKENS", "")
	t.Setenv("CHUNK_MAX_TOKENS", "")
	t.Setenv("CHUNK_OVERLAP_TOKENS", "")
	t.Setenv("INGEST_EMBED_CONCURRENCY", "")
	t.Setenv("RECONCILE_EVERY_SEC", "")
	t.Setenv("RECONCILE_STUCK_DELETING_MIN", "")

	got := loadIngest()

	want := Ingest{
		WorkerID:                    "",
		ChunkerVersion:              "heading-v1",
		ChunkTargetTokens:           512,
		ChunkMaxTokens:              768,
		ChunkOverlapTokens:          50,
		EmbedConcurrency:            2,
		ReconcileEvery:              30 * time.Second,
		ReconcileStuckDeletingAfter: 10 * time.Minute,
	}

	if got != want {
		t.Fatalf("loadIngest() = %+v, want %+v", got, want)
	}
}

func TestLoadIngest_FromEnvironment(t *testing.T) {
	t.Setenv("WORKER_ID", "worker-42")
	t.Setenv("CHUNKER_VERSION", "heading-v2")
	t.Setenv("CHUNK_TARGET_TOKENS", "600")
	t.Setenv("CHUNK_MAX_TOKENS", "900")
	t.Setenv("CHUNK_OVERLAP_TOKENS", "75")
	t.Setenv("INGEST_EMBED_CONCURRENCY", "4")
	t.Setenv("RECONCILE_EVERY_SEC", "60")
	t.Setenv("RECONCILE_STUCK_DELETING_MIN", "20")

	got := loadIngest()

	want := Ingest{
		WorkerID:                    "worker-42",
		ChunkerVersion:              "heading-v2",
		ChunkTargetTokens:           600,
		ChunkMaxTokens:              900,
		ChunkOverlapTokens:          75,
		EmbedConcurrency:            4,
		ReconcileEvery:              60 * time.Second,
		ReconcileStuckDeletingAfter: 20 * time.Minute,
	}

	if got != want {
		t.Fatalf("loadIngest() = %+v, want %+v", got, want)
	}
}
