// Package compat checks embedding/vector provider configuration consistency.
package compat

import (
	"context"
	"fmt"

	"github.com/suveshmoza/ragdesk/backend/internal/config"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
)

const pgvectorRequiredDim = 768

// ExpectedEmbeddingDimension returns the dimension required for the active vector profile.
// When EMBEDDING_DIMENSION is unset (0), pgvector defaults to 768.
func ExpectedEmbeddingDimension(cfg config.Config) int {
	if cfg.EmbeddingDimension > 0 {
		return cfg.EmbeddingDimension
	}
	if cfg.VectorProvider == config.VectorPGVector {
		return pgvectorRequiredDim
	}
	return 0
}

// CheckCompatibility verifies embedding dimensions against config / pgvector constraints.
// When cfg.ReadyRequireProviders is true, also probes vec.Health and a single embed("ping").
func CheckCompatibility(ctx context.Context, cfg config.Config, emb embedding.Client, vec vector.Store) error {
	if emb == nil {
		return providers.NewError(providers.KindInvalidRequest, "embedding client is required")
	}
	info := emb.ModelInfo()
	expected := ExpectedEmbeddingDimension(cfg)
	if expected <= 0 {
		return providers.NewError(providers.KindInvalidRequest, "embedding dimension is not configured")
	}
	if info.Dimensions != expected {
		return providers.NewError(providers.KindInvalidRequest, fmt.Sprintf("embedding dimensions %d != configured %d", info.Dimensions, expected))
	}
	if cfg.VectorProvider == config.VectorPGVector && expected != pgvectorRequiredDim {
		return providers.NewError(providers.KindInvalidRequest, "pgvector requires embedding dimension 768")
	}
	if !cfg.ReadyRequireProviders {
		return nil
	}
	if vec != nil {
		if err := vec.Health(ctx); err != nil {
			return err
		}
	}
	if _, err := emb.Embed(ctx, []string{"ping"}); err != nil {
		return err
	}
	return nil
}
