package config_test

import (
	"strings"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/config"
)

func setLocalDefaults(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("SHUTDOWN_TIMEOUT_SEC", "")
	t.Setenv("READY_REQUIRE_DB", "false")
	t.Setenv("DATABASE_URL", "postgres://ragdesk:local-only@localhost:5432/ragdesk?sslmode=disable")
	t.Setenv("SESSION_SECRET", "test-session-secret-min-16")
	t.Setenv("VECTOR_PROVIDER", "pgvector")
	t.Setenv("EMBEDDING_PROVIDER", "ollama")
	t.Setenv("EMBEDDING_MODEL", "nomic-embed-text")
	t.Setenv("LLM_PROVIDER", "ollama")
	t.Setenv("LLM_MODEL", "llama3.2")
	t.Setenv("OLLAMA_BASE_URL", "http://localhost:11434")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("PINECONE_API_KEY", "")
	t.Setenv("PINECONE_INDEX", "")
	t.Setenv("EMBEDDING_DIMENSION", "")
}

func TestLoadDefaults(t *testing.T) {
	setLocalDefaults(t)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("HTTPAddr = %q, want :8080", cfg.HTTPAddr)
	}
	if cfg.VectorProvider != config.VectorPGVector {
		t.Fatalf("VectorProvider = %q", cfg.VectorProvider)
	}
	if cfg.OpenAIBaseURL != "https://api.openai.com/v1" {
		t.Fatalf("OpenAIBaseURL = %q", cfg.OpenAIBaseURL)
	}
}

func TestLoadOpenAIBaseURL(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("EMBEDDING_PROVIDER", "openai")
	t.Setenv("LLM_PROVIDER", "openai")
	t.Setenv("EMBEDDING_MODEL", "text-embedding-nomic-embed-text-v1.5")
	t.Setenv("LLM_MODEL", "chat")
	t.Setenv("OPENAI_API_KEY", "lm-studio")
	t.Setenv("OPENAI_BASE_URL", "http://localhost:1234/v1")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.OpenAIBaseURL != "http://localhost:1234/v1" {
		t.Fatalf("OpenAIBaseURL = %q", cfg.OpenAIBaseURL)
	}
}

func TestLoadInvalidAppEnv(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("APP_ENV", "staging")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for invalid APP_ENV")
	}
}

func TestLoadReadyRequireDBWithoutDatabaseURL(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("READY_REQUIRE_DB", "true")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("VECTOR_PROVIDER", "qdrant")
	t.Setenv("QDRANT_URL", "http://localhost:6333")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error when READY_REQUIRE_DB without DATABASE_URL")
	}
	if strings.Contains(err.Error(), "postgres://") {
		t.Fatalf("error leaked connection material: %s", err.Error())
	}
}

func TestLoadPGVectorRequiresDatabaseURL(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("DATABASE_URL", "")
	t.Setenv("VECTOR_PROVIDER", "pgvector")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for pgvector without DATABASE_URL")
	}
}

func TestLoadPineconeRequiresKeys(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("VECTOR_PROVIDER", "pinecone")
	t.Setenv("PINECONE_API_KEY", "")
	t.Setenv("PINECONE_INDEX", "idx")
	t.Setenv("EMBEDDING_DIMENSION", "1536")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for pinecone without API key")
	}
}

func TestLoadOpenAILLMRequiresKey(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("LLM_PROVIDER", "openai")
	t.Setenv("LLM_MODEL", "gpt-4o-mini")
	t.Setenv("OPENAI_API_KEY", "")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for openai llm without key")
	}
}

func TestLoadInvalidShutdownTimeout(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("SHUTDOWN_TIMEOUT_SEC", "0")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for SHUTDOWN_TIMEOUT_SEC=0")
	}
}

func TestRedactedOmitsSecrets(t *testing.T) {
	cfg := config.Config{
		AppEnv:          "development",
		HTTPAddr:        ":8080",
		LogLevel:        "info",
		DatabaseURL:     "postgres://user:supersecret@localhost:5432/ragdesk",
		OpenAIAPIKey:    "sk-secret",
		AnthropicAPIKey: "anthropic-secret",
		PineconeAPIKey:  "pinecone-secret",
		SessionSecret:   "session-secret",
		VectorProvider:  config.VectorPGVector,
		EmbeddingModel:  "nomic-embed-text",
		LLMModel:        "llama3.2",
		OllamaBaseURL:   "http://ollama:11434",
	}
	redacted := cfg.Redacted()
	for _, v := range redacted {
		s, ok := v.(string)
		if !ok {
			continue
		}
		for _, secret := range []string{"supersecret", "sk-secret", "anthropic-secret", "pinecone-secret", "session-secret", "postgres://"} {
			if strings.Contains(s, secret) {
				t.Fatalf("redacted config contains %q: %#v", secret, redacted)
			}
		}
	}
	if redacted["database_url_set"] != true {
		t.Fatalf("database_url_set = %#v, want true", redacted["database_url_set"])
	}
}
