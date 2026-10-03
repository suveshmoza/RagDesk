package config

import (
	"fmt"
	"os"
	"strings"
)

const (
	VectorPGVector = "pgvector"
	VectorQdrant   = "qdrant"
	VectorPinecone = "pinecone"
	EmbedOllama    = "ollama"
	EmbedOpenAI    = "openai"
	LLMOllama      = "ollama"
	LLMOpenAI      = "openai"
	LLMAnthropic   = "anthropic"
)

type Provider struct {
	Vector       Vector
	Embedding    Model
	LLM          Model
	OllamaURL    string
	OpenAIURL    string
	OpenAIKey    Secret
	AnthropicKey Secret
}

type Vector struct {
	Name              string
	QdrantURL         string
	PineconeKey       Secret
	PineconeIndex     string
	PineconeNamespace string
	Dimension         int
}

type Model struct {
	Name  string
	Model string
}

func loadProvider() Provider {
	return Provider{
		Vector: Vector{
			Name:              strings.ToLower(getenv("VECTOR_PROVIDER", VectorPGVector)),
			QdrantURL:         getenv("QDRANT_URL", "http://localhost:6333"),
			PineconeKey:       Secret(os.Getenv("PINECONE_API_KEY")),
			PineconeIndex:     os.Getenv("PINECONE_INDEX"),
			PineconeNamespace: getenv("PINECONE_NAMESPACE", "default"),
			Dimension:         getenvInt("EMBEDDING_DIMENSION", 0),
		},
		Embedding: Model{
			Name:  strings.ToLower(getenv("EMBEDDING_PROVIDER", EmbedOllama)),
			Model: getenv("EMBEDDING_MODEL", "nomic-embed-text"),
		},
		LLM: Model{
			Name:  strings.ToLower(getenv("LLM_PROVIDER", LLMOllama)),
			Model: getenv("LLM_MODEL", "llama3.2"),
		},
		OllamaURL:    getenv("OLLAMA_BASE_URL", "http://localhost:11434"),
		OpenAIURL:    getenv("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		OpenAIKey:    Secret(os.Getenv("OPENAI_API_KEY")),
		AnthropicKey: Secret(os.Getenv("ANTHROPIC_API_KEY")),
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
	case VectorQdrant:
		if strings.TrimSpace(p.Vector.QdrantURL) == "" {
			return fmt.Errorf("QDRANT_URL is required when VECTOR_PROVIDER=qdrant")
		}
	case VectorPinecone:
		if !p.Vector.PineconeKey.Set() {
			return fmt.Errorf("PINECONE_API_KEY is required when VECTOR_PROVIDER=pinecone")
		}
		if strings.TrimSpace(p.Vector.PineconeIndex) == "" {
			return fmt.Errorf("PINECONE_INDEX is required when VECTOR_PROVIDER=pinecone")
		}
		if strings.TrimSpace(p.Vector.PineconeNamespace) == "" {
			return fmt.Errorf("PINECONE_NAMESPACE is required when VECTOR_PROVIDER=pinecone")
		}
		if p.Vector.Dimension <= 0 {
			return fmt.Errorf("EMBEDDING_DIMENSION must be > 0 when VECTOR_PROVIDER=pinecone")
		}
	default:
		return fmt.Errorf("VECTOR_PROVIDER must be one of pgvector, qdrant, pinecone")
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
	case LLMAnthropic:
		if !p.AnthropicKey.Set() {
			return fmt.Errorf("ANTHROPIC_API_KEY is required when LLM_PROVIDER=anthropic")
		}
		if strings.TrimSpace(p.LLM.Model) == "" {
			return fmt.Errorf("LLM_MODEL is required when LLM_PROVIDER=anthropic")
		}
	default:
		return fmt.Errorf("LLM_PROVIDER must be one of ollama, openai, anthropic")
	}
	return nil
}
