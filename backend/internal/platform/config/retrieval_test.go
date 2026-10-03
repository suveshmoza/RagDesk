package config

import (
	"testing"
	"time"
)

func validRetrieval() Retrieval {
	return Retrieval{
		EmbedTimeout:       30 * time.Second,
		TopK:               8,
		HybridRerank:       false,
		HybridVectorWeight: 0.7,
		MaxContextChunks:   6,
		ContextTokenBudget: 3000,
		MinVectorScore:     0,
		MaxQuestionChars:   4000,
	}
}

func TestRetrieval_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Retrieval)
		wantErr bool
	}{
		{
			name:    "valid config",
			modify:  func(r *Retrieval) {},
			wantErr: false,
		},
		{
			name: "zero embed timeout",
			modify: func(r *Retrieval) {
				r.EmbedTimeout = 0
			},
			wantErr: true,
		},
		{
			name: "negative embed timeout",
			modify: func(r *Retrieval) {
				r.EmbedTimeout = -time.Second
			},
			wantErr: true,
		},
		{
			name: "zero top k",
			modify: func(r *Retrieval) {
				r.TopK = 0
			},
			wantErr: true,
		},
		{
			name: "negative top k",
			modify: func(r *Retrieval) {
				r.TopK = -1
			},
			wantErr: true,
		},
		{
			name: "hybrid vector weight zero",
			modify: func(r *Retrieval) {
				r.HybridVectorWeight = 0
			},
			wantErr: false,
		},
		{
			name: "hybrid vector weight one",
			modify: func(r *Retrieval) {
				r.HybridVectorWeight = 1
			},
			wantErr: false,
		},
		{
			name: "hybrid vector weight below zero",
			modify: func(r *Retrieval) {
				r.HybridVectorWeight = -0.1
			},
			wantErr: true,
		},
		{
			name: "hybrid vector weight above one",
			modify: func(r *Retrieval) {
				r.HybridVectorWeight = 1.1
			},
			wantErr: true,
		},
		{
			name: "zero max context chunks",
			modify: func(r *Retrieval) {
				r.MaxContextChunks = 0
			},
			wantErr: true,
		},
		{
			name: "zero context token budget",
			modify: func(r *Retrieval) {
				r.ContextTokenBudget = 0
			},
			wantErr: true,
		},
		{
			name: "zero min vector score",
			modify: func(r *Retrieval) {
				r.MinVectorScore = 0
			},
			wantErr: false,
		},
		{
			name: "negative min vector score",
			modify: func(r *Retrieval) {
				r.MinVectorScore = -0.1
			},
			wantErr: true,
		},
		{
			name: "zero max question chars",
			modify: func(r *Retrieval) {
				r.MaxQuestionChars = 0
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validRetrieval()
			tt.modify(&cfg)
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Retrieval.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadRetrieval_Defaults(t *testing.T) {
	t.Setenv("RETRIEVAL_EMBED_TIMEOUT_SEC", "")
	t.Setenv("RETRIEVAL_TOP_K", "")
	t.Setenv("RETRIEVAL_HYBRID_RERANK", "")
	t.Setenv("RETRIEVAL_HYBRID_VECTOR_WEIGHT", "")
	t.Setenv("RETRIEVAL_MAX_CONTEXT_CHUNKS", "")
	t.Setenv("RETRIEVAL_CONTEXT_TOKEN_BUDGET", "")
	t.Setenv("RETRIEVAL_MIN_VECTOR_SCORE", "")
	t.Setenv("MAX_QUESTION_CHARS", "")

	got := loadRetrieval()
	want := Retrieval{
		EmbedTimeout:       30 * time.Second,
		TopK:               8,
		HybridRerank:       false,
		HybridVectorWeight: 0.7,
		MaxContextChunks:   6,
		ContextTokenBudget: 3000,
		MinVectorScore:     0,
		MaxQuestionChars:   4000,
	}

	if got != want {
		t.Fatalf("loadRetrieval() = %v, want %v", got, want)
	}
}

func TestLoadRetrieval_Custom(t *testing.T) {
	t.Setenv("RETRIEVAL_EMBED_TIMEOUT_SEC", "60")
	t.Setenv("RETRIEVAL_TOP_K", "16")
	t.Setenv("RETRIEVAL_HYBRID_RERANK", "true")
	t.Setenv("RETRIEVAL_HYBRID_VECTOR_WEIGHT", "0.8")
	t.Setenv("RETRIEVAL_MAX_CONTEXT_CHUNKS", "12")
	t.Setenv("RETRIEVAL_CONTEXT_TOKEN_BUDGET", "6000")
	t.Setenv("RETRIEVAL_MIN_VECTOR_SCORE", "0.1")
	t.Setenv("MAX_QUESTION_CHARS", "8000")

	got := loadRetrieval()
	want := Retrieval{
		EmbedTimeout:       60 * time.Second,
		TopK:               16,
		HybridRerank:       true,
		HybridVectorWeight: 0.8,
		MaxContextChunks:   12,
		ContextTokenBudget: 6000,
		MinVectorScore:     0.1,
		MaxQuestionChars:   8000,
	}

	if got != want {
		t.Fatalf("loadRetrieval() = %v, want %v", got, want)
	}
}
