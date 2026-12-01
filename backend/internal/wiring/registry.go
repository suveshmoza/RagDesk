package wiring

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/suveshmoza/ragdesk/backend/internal/compat"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	embedollama "github.com/suveshmoza/ragdesk/backend/internal/embedding/ollama"
	embedopenai "github.com/suveshmoza/ragdesk/backend/internal/embedding/openai"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	llmollama "github.com/suveshmoza/ragdesk/backend/internal/llm/ollama"
	llmopenai "github.com/suveshmoza/ragdesk/backend/internal/llm/openai"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/providers/httpclient"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
	vecpg "github.com/suveshmoza/ragdesk/backend/internal/store/vector/pgvector"
)

// EmbeddingFactory builds an embedding client from config.
type EmbeddingFactory func(cfg config.Config, dim int) (embedding.Client, error)

// LLMFactory builds an LLM client from config.
type LLMFactory func(cfg config.Config) (llm.Client, error)

// VectorFactory builds a vector store from config and a pool.
type VectorFactory func(cfg config.Config, pool *pgxpool.Pool, dim int) (vector.Store, error)

// Registry maps provider names to constructors. Registration is explicit (no init side effects).
type Registry struct {
	embeddings map[string]EmbeddingFactory
	llms       map[string]LLMFactory
	vectors    map[string]VectorFactory
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{
		embeddings: map[string]EmbeddingFactory{},
		llms:       map[string]LLMFactory{},
		vectors:    map[string]VectorFactory{},
	}
}

func (r *Registry) RegisterEmbedding(name string, f EmbeddingFactory) {
	r.embeddings[strings.ToLower(strings.TrimSpace(name))] = f
}

func (r *Registry) RegisterLLM(name string, f LLMFactory) {
	r.llms[strings.ToLower(strings.TrimSpace(name))] = f
}

func (r *Registry) RegisterVector(name string, f VectorFactory) {
	r.vectors[strings.ToLower(strings.TrimSpace(name))] = f
}

// DefaultRegistry registers the built-in Ollama/OpenAI/pgvector factories.
// All HTTP provider adapters share one *http.Client (connection pool + timeouts).
func DefaultRegistry() *Registry {
	sharedHTTP := httpclient.NewHTTP(120 * time.Second)
	return DefaultRegistryWithHTTP(sharedHTTP)
}

// DefaultRegistryWithHTTP is like DefaultRegistry but injects hc into every adapter.
func DefaultRegistryWithHTTP(hc *http.Client) *Registry {
	if hc == nil {
		hc = httpclient.NewHTTP(120 * time.Second)
	}
	r := NewRegistry()
	r.RegisterEmbedding(config.EmbedOllama, func(cfg config.Config, dim int) (embedding.Client, error) {
		return embedollama.New(embedollama.Options{
			BaseURL:    cfg.Provider.OllamaURL,
			Model:      cfg.Provider.Embedding.Model,
			Dimensions: dim,
			HTTPClient: hc,
		})
	})
	r.RegisterEmbedding(config.EmbedOpenAI, func(cfg config.Config, dim int) (embedding.Client, error) {
		return embedopenai.New(embedopenai.Options{
			BaseURL:    cfg.Provider.OpenAIURL,
			APIKey:     cfg.Provider.OpenAIKey.Value(),
			Model:      cfg.Provider.Embedding.Model,
			Dimensions: dim,
			HTTPClient: hc,
		})
	})
	r.RegisterLLM(config.LLMOllama, func(cfg config.Config) (llm.Client, error) {
		return llmollama.New(llmollama.Options{
			BaseURL:    cfg.Provider.OllamaURL,
			Model:      cfg.Provider.LLM.Model,
			HTTPClient: hc,
		})
	})
	r.RegisterLLM(config.LLMOpenAI, func(cfg config.Config) (llm.Client, error) {
		return llmopenai.New(llmopenai.Options{
			BaseURL:    cfg.Provider.OpenAIURL,
			APIKey:     cfg.Provider.OpenAIKey.Value(),
			Model:      cfg.Provider.LLM.Model,
			HTTPClient: hc,
		})
	})
	r.RegisterVector(config.VectorPGVector, func(cfg config.Config, pool *pgxpool.Pool, dim int) (vector.Store, error) {
		return vecpg.New(pool, vecpg.Options{
			Dimensions:     dim,
			EmbeddingModel: cfg.Provider.Embedding.Model,
		})
	})
	return r
}

var defaultReg = DefaultRegistry()

func (r *Registry) Embedding(cfg config.Config) (embedding.Client, error) {
	dim := compat.ExpectedEmbeddingDimension(cfg)
	if dim <= 0 {
		return nil, fmt.Errorf("embedding dimension is not configured")
	}
	name := strings.ToLower(strings.TrimSpace(cfg.Provider.Embedding.Name))
	f, ok := r.embeddings[name]
	if !ok {
		return nil, fmt.Errorf("unsupported embedding provider %q (have %s)", cfg.Provider.Embedding.Name, joinNames(r.embeddings))
	}
	client, err := f(cfg, dim)
	if err != nil {
		return nil, err
	}
	return embedding.Traced(embedding.WithRetry(client, providers.DefaultRetry)), nil
}

func (r *Registry) LLM(cfg config.Config) (llm.Client, error) {
	name := strings.ToLower(strings.TrimSpace(cfg.Provider.LLM.Name))
	f, ok := r.llms[name]
	if !ok {
		return nil, fmt.Errorf("unsupported llm provider %q (have %s)", cfg.Provider.LLM.Name, joinNames(r.llms))
	}
	client, err := f(cfg)
	if err != nil {
		return nil, err
	}
	return llm.Traced(llm.WithRetry(client, providers.DefaultRetry)), nil
}

func (r *Registry) Vector(cfg config.Config, pool *pgxpool.Pool) (vector.Store, error) {
	dim := compat.ExpectedEmbeddingDimension(cfg)
	if dim <= 0 {
		return nil, fmt.Errorf("embedding dimension is not configured")
	}
	name := strings.ToLower(strings.TrimSpace(cfg.Provider.Vector.Name))
	f, ok := r.vectors[name]
	if !ok {
		return nil, fmt.Errorf("unsupported vector provider %q (have %s)", cfg.Provider.Vector.Name, joinNames(r.vectors))
	}
	store, err := f(cfg, pool, dim)
	if err != nil {
		return nil, err
	}
	return vector.Traced(store), nil
}

func joinNames[T any](m map[string]T) string {
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}
