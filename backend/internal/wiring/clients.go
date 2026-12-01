// Package wiring constructs concrete embedding, vector, and LLM clients from config.
package wiring

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
)

// NewEmbeddingClient builds the configured embedding.Client via the default registry.
func NewEmbeddingClient(cfg config.Config) (embedding.Client, error) {
	return defaultReg.Embedding(cfg)
}

// NewVectorStore builds the configured vector.Store via the default registry.
func NewVectorStore(cfg config.Config, pool *pgxpool.Pool) (vector.Store, error) {
	return defaultReg.Vector(cfg, pool)
}

// NewLLMClient builds the configured llm.Client via the default registry.
func NewLLMClient(cfg config.Config) (llm.Client, error) {
	return defaultReg.LLM(cfg)
}
