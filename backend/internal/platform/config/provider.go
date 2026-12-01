package config

import (
	"fmt"
	"os"
	"strings"
)

const (
	VectorPGVector = "pgvector"
	EmbedOllama    = "ollama"
	EmbedOpenAI    = "openai"
	LLMOllama      = "ollama"
	LLMOpenAI      = "openai"
)

type Provider struct {
	Vector    Vector
	Embedding Model
	LLM       Model
	OllamaURL string
	OpenAIURL string
	OpenAIKey Secret
}

type Vector struct {
	Name      string
	Dimension int
}

type Model struct {
	Name  string
	Model string
}

func loadProvider() Provider {
	return Provider{
		Vector: Vector{
			Name:      strings.ToLower(getenv("VECTOR_PROVIDER", VectorPGVector)),
			Dimension: getenvInt("EMBEDDING_DIMENSION", 0),
		},
		Embedding: Model{
			Name:  strings.ToLower(getenv("EMBEDDING_PROVIDER", EmbedOllama)),
			Model: getenv("EMBEDDING_MODEL", "nomic-embed-text"),
		},
		LLM: Model{
			Name:  strings.ToLower(getenv("LLM_PROVIDER", LLMOllama)),
			Model: getenv("LLM_MODEL", "llama3.2"),
		},
		OllamaURL: getenv("OLLAMA_BASE_URL", "http://localhost:11434"),
		OpenAIURL: getenv("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		OpenAIKey: Secret(os.Getenv("OPENAI_API_KEY")),
	}
}

func (p Provider) Validate(databaseURL string) error {
	if p.Vector.Name == VectorPGVector && p.Vector.Dimension > 0 && p.Vector.Dimension != 768 {
		return fmt.Errorf("EMBEDDING_DIMENSION must be 768 when VECTOR_PROVIDER=pgvector")
	}

	switch p.Vector.Name {
	case VectorPGVector:
		if strings.TrimSpace(databaseURL) == "" {
			return fmt.Errorf("DATABASE_URL is required when VECTOR_PROVIDER=pgvector")
		}
	default:
		return fmt.Errorf("VECTOR_PROVIDER must be pgvector (hosted providers are deferred)")
	}

	switch p.Embedding.Name {
	case EmbedOllama:
		if strings.TrimSpace(p.OllamaURL) == "" {
			return fmt.Errorf("OLLAMA_BASE_URL is required when EMBEDDING_PROVIDER=ollama")
		}
		if strings.TrimSpace(p.Embedding.Model) == "" {
			return fmt.Errorf("EMBEDDING_MODEL is required when EMBEDDING_PROVIDER=ollama")
		}
	case EmbedOpenAI:
		if strings.TrimSpace(p.OpenAIURL) == "" {
			return fmt.Errorf("OPENAI_BASE_URL is required when EMBEDDING_PROVIDER=openai")
		}
		if !p.OpenAIKey.Set() {
			return fmt.Errorf("OPENAI_API_KEY is required when EMBEDDING_PROVIDER=openai")
		}
		if strings.TrimSpace(p.Embedding.Model) == "" {
			return fmt.Errorf("EMBEDDING_MODEL is required when EMBEDDING_PROVIDER=openai")
		}
	default:
		return fmt.Errorf("EMBEDDING_PROVIDER must be one of ollama, openai")
	}

	switch p.LLM.Name {
	case LLMOllama:
		if strings.TrimSpace(p.OllamaURL) == "" {
			return fmt.Errorf("OLLAMA_BASE_URL is required when LLM_PROVIDER=ollama")
		}
		if strings.TrimSpace(p.LLM.Model) == "" {
			return fmt.Errorf("LLM_MODEL is required when LLM_PROVIDER=ollama")
		}
	case LLMOpenAI:
		if strings.TrimSpace(p.OpenAIURL) == "" {
			return fmt.Errorf("OPENAI_BASE_URL is required when LLM_PROVIDER=openai")
		}
		if !p.OpenAIKey.Set() {
			return fmt.Errorf("OPENAI_API_KEY is required when LLM_PROVIDER=openai")
		}
		if strings.TrimSpace(p.LLM.Model) == "" {
			return fmt.Errorf("LLM_MODEL is required when LLM_PROVIDER=openai")
		}
	default:
		return fmt.Errorf("LLM_PROVIDER must be one of ollama, openai")
	}
	return nil
}
