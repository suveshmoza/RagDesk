// Package wiring constructs concrete embedding, vector, and LLM clients from config.
package wiring

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/suveshmoza/ragdesk/backend/internal/compat"
	"github.com/suveshmoza/ragdesk/backend/internal/config"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	embedollama "github.com/suveshmoza/ragdesk/backend/internal/embedding/ollama"
	embedopenai "github.com/suveshmoza/ragdesk/backend/internal/embedding/openai"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	llmollama "github.com/suveshmoza/ragdesk/backend/internal/llm/ollama"
	llmopenai "github.com/suveshmoza/ragdesk/backend/internal/llm/openai"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
	vecpg "github.com/suveshmoza/ragdesk/backend/internal/store/vector/pgvector"
)

// NewEmbeddingClient builds the configured embedding.Client.
func NewEmbeddingClient(cfg config.Config) (embedding.Client, error) {
	dim := compat.ExpectedEmbeddingDimension(cfg)
	if dim <= 0 {
		return nil, fmt.Errorf("embedding dimension is not configured")
	}
	switch cfg.EmbeddingProvider {
	case config.EmbedOllama:
		return embedollama.New(embedollama.Options{
			BaseURL:    cfg.OllamaBaseURL,
			Model:      cfg.EmbeddingModel,
			Dimensions: dim,
		})
	case config.EmbedOpenAI:
		return embedopenai.New(embedopenai.Options{
			BaseURL:    cfg.OpenAIBaseURL,
			APIKey:     cfg.OpenAIAPIKey,
			Model:      cfg.EmbeddingModel,
			Dimensions: dim,
		})
	default:
		return nil, fmt.Errorf("unsupported embedding provider %q", cfg.EmbeddingProvider)
	}
}

// NewVectorStore builds the configured vector.Store.
func NewVectorStore(cfg config.Config, pool *pgxpool.Pool) (vector.Store, error) {
	dim := compat.ExpectedEmbeddingDimension(cfg)
	if dim <= 0 {
		return nil, fmt.Errorf("embedding dimension is not configured")
	}
	switch cfg.VectorProvider {
	case config.VectorPGVector:
		return vecpg.New(pool, vecpg.Options{
			Dimensions:     dim,
			EmbeddingModel: cfg.EmbeddingModel,
		})
	default:
		return nil, fmt.Errorf("unsupported vector provider %q", cfg.VectorProvider)
	}
}

// NewLLMClient builds the configured llm.Client.
func NewLLMClient(cfg config.Config) (llm.Client, error) {
	switch cfg.LLMProvider {
	case config.LLMOLllama:
		return llmollama.New(llmollama.Options{
			BaseURL: cfg.OllamaBaseURL,
			Model:   cfg.LLMModel,
		})
	case config.LLMOpenAI:
		return llmopenai.New(llmopenai.Options{
			BaseURL: cfg.OpenAIBaseURL,
			APIKey:  cfg.OpenAIAPIKey,
			Model:   cfg.LLMModel,
		})
	default:
		return nil, fmt.Errorf("unsupported llm provider %q", cfg.LLMProvider)
	}
}
