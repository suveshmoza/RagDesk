package config

import (
	"fmt"
	"time"
)

type Retrieval struct {
	EmbedTimeout       time.Duration
	TopK               int
	HybridRerank       bool
	HybridVectorWeight float64
	MaxContextChunks   int
	ContextTokenBudget int
	MinVectorScore     float64
	MaxQuestionChars   int
}

func loadRetrieval() Retrieval {
	return Retrieval{
		EmbedTimeout:       time.Duration(getenvInt("RETRIEVAL_EMBED_TIMEOUT_SEC", 30)) * time.Second,
		TopK:               getenvInt("RETRIEVAL_TOP_K", 8),
		HybridRerank:       getenvBool("RETRIEVAL_HYBRID_RERANK", false),
		HybridVectorWeight: getenvFloat("RETRIEVAL_HYBRID_VECTOR_WEIGHT", 0.7),
		MaxContextChunks:   getenvInt("RETRIEVAL_MAX_CONTEXT_CHUNKS", 6),
		ContextTokenBudget: getenvInt("RETRIEVAL_CONTEXT_TOKEN_BUDGET", 3000),
		MinVectorScore:     getenvFloat("RETRIEVAL_MIN_VECTOR_SCORE", 0),
		MaxQuestionChars:   getenvInt("MAX_QUESTION_CHARS", 4000),
	}
}

func (r Retrieval) Validate() error {
	if r.EmbedTimeout <= 0 {
		return fmt.Errorf("RETRIEVAL_EMBED_TIMEOUT_SEC must be positive")
	}
	if r.TopK <= 0 {
		return fmt.Errorf("RETRIEVAL_TOP_K must be positive")
	}
	if r.HybridVectorWeight < 0 || r.HybridVectorWeight > 1 {
		return fmt.Errorf("RETRIEVAL_HYBRID_VECTOR_WEIGHT must be between 0 and 1")
	}
	if r.MaxContextChunks <= 0 {
		return fmt.Errorf("RETRIEVAL_MAX_CONTEXT_CHUNKS must be positive")
	}
	if r.ContextTokenBudget <= 0 {
		return fmt.Errorf("RETRIEVAL_CONTEXT_TOKEN_BUDGET must be positive")
	}
	if r.MinVectorScore < 0 {
		return fmt.Errorf("RETRIEVAL_MIN_VECTOR_SCORE must be >= 0")
	}
	if r.MaxQuestionChars <= 0 {
		return fmt.Errorf("MAX_QUESTION_CHARS must be positive")
	}
	return nil
}
