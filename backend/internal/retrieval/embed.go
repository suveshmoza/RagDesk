package retrieval

import (
	"context"
	"fmt"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

// EmbedResult is the query embedding used for vector search.
type EmbedResult struct {
	Vector   []float32
	Provider string
	Model    string
	Dims     int
}

// EmbedQuestion embeds a cleaned question with a deadline and fail-closed dim checks.
// expectedDim should be compat.ExpectedEmbeddingDimension(cfg); it must match
// emb.ModelInfo().Dimensions and the returned vector length.
func EmbedQuestion(ctx context.Context, emb embedding.Client, question string, expectedDim int, timeout time.Duration) (EmbedResult, error) {
	var out EmbedResult
	if emb == nil {
		return out, providers.NewError(providers.KindInvalidRequest, "embedding client is required")
	}
	if question == "" {
		return out, providers.NewError(providers.KindInvalidRequest, "question is empty")
	}
	if expectedDim <= 0 {
		return out, providers.NewError(providers.KindInvalidRequest, "expected embedding dimension is not configured")
	}
	if timeout <= 0 {
		return out, providers.NewError(providers.KindInvalidRequest, "embed timeout must be positive")
	}

	info := emb.ModelInfo()
	if info.Dimensions != expectedDim {
		return out, providers.NewError(
			providers.KindInvalidRequest,
			fmt.Sprintf("embedding dimensions %d != configured %d", info.Dimensions, expectedDim),
		)
	}

	embedCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	vecs, err := emb.Embed(embedCtx, []string{question})
	if err != nil {
		return out, err
	}
	if len(vecs) != 1 {
		return out, providers.NewError(providers.KindUnavailable, "embedding batch size mismatch")
	}
	if len(vecs[0]) != expectedDim {
		return out, providers.NewError(
			providers.KindInvalidRequest,
			fmt.Sprintf("embedding vector length %d != configured %d", len(vecs[0]), expectedDim),
		)
	}

	out = EmbedResult{
		Vector:   vecs[0],
		Provider: info.Provider,
		Model:    info.Model,
		Dims:     expectedDim,
	}
	return out, nil
}
