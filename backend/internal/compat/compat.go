// Package compat checks embedding/vector provider configuration consistency.
package compat

import (
	"fmt"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

const pgvectorRequiredDim = 768

// ExpectedEmbeddingDimension returns the dimension required for the active vector profile.
// When EMBEDDING_DIMENSION is unset (0), pgvector defaults to 768.
func ExpectedEmbeddingDimension(cfg config.Config) int {
	if cfg.Provider.Vector.Dimension > 0 {
		return cfg.Provider.Vector.Dimension
	}
	if cfg.Provider.Vector.Name == config.VectorPGVector {
		return pgvectorRequiredDim
	}
	return 0
}

// CheckCompatibility verifies embedding dimensions against config and pgvector constraints.
func CheckCompatibility(cfg config.Config, emb embedding.Client) error {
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
	if cfg.Provider.Vector.Name == config.VectorPGVector && expected != pgvectorRequiredDim {
		return providers.NewError(providers.KindInvalidRequest, "pgvector requires embedding dimension 768")
	}
	return nil
}
