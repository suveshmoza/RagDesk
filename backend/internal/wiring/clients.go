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
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
	vecpg "github.com/suveshmoza/ragdesk/backend/internal/store/vector/pgvector"
)

// NewEmbeddingClient builds the configured embedding.Client.
func NewEmbeddingClient(cfg config.Config) (embedding.Client, error) {
	dim := compat.ExpectedEmbeddingDimension(cfg)
	if dim <= 0 {
		return nil, fmt.Errorf("embedding dimension is not configured")
	}
	var client embedding.Client
	var err error
	switch cfg.EmbeddingProvider {
	case config.EmbedOllama:
		client, err = embedollama.New(embedollama.Options{
			BaseURL:    cfg.OllamaBaseURL,
			Model:      cfg.EmbeddingModel,
			Dimensions: dim,
		})
	case config.EmbedOpenAI:
		client, err = embedopenai.New(embedopenai.Options{
			BaseURL:    cfg.OpenAIBaseURL,
			APIKey:     cfg.OpenAIAPIKey,
			Model:      cfg.EmbeddingModel,
			Dimensions: dim,
		})
	default:
		return nil, fmt.Errorf("unsupported embedding provider %q", cfg.EmbeddingProvider)
	}
	if err != nil {
		return nil, err
	}
	return embedding.Traced(client), nil
}

// NewVectorStore builds the configured vector.Store.
func NewVectorStore(cfg config.Config, pool *pgxpool.Pool) (vector.Store, error) {
	dim := compat.ExpectedEmbeddingDimension(cfg)
	if dim <= 0 {
		return nil, fmt.Errorf("embedding dimension is not configured")
	}
	switch cfg.VectorProvider {
	case config.VectorPGVector:
		store, err := vecpg.New(pool, vecpg.Options{
			Dimensions:     dim,
			EmbeddingModel: cfg.EmbeddingModel,
		})
		if err != nil {
			return nil, err
		}
		return vector.Traced(store), nil
	default:
		return nil, fmt.Errorf("unsupported vector provider %q", cfg.VectorProvider)
	}
}

// NewLLMClient builds the configured llm.Client.
func NewLLMClient(cfg config.Config) (llm.Client, error) {
	var client llm.Client
	var err error
	switch cfg.LLMProvider {
	case config.LLMOLllama:
		client, err = llmollama.New(llmollama.Options{
			BaseURL: cfg.OllamaBaseURL,
			Model:   cfg.LLMModel,
		})
	case config.LLMOpenAI:
		client, err = llmopenai.New(llmopenai.Options{
			BaseURL: cfg.OpenAIBaseURL,
			APIKey:  cfg.OpenAIAPIKey,
			Model:   cfg.LLMModel,
		})
	default:
		return nil, fmt.Errorf("unsupported llm provider %q", cfg.LLMProvider)
	}
	if err != nil {
		return nil, err
	}
	return llm.Traced(client), nil
}

func init() {
	observability.SetResultLabeler(providers.ResultLabel)
}
