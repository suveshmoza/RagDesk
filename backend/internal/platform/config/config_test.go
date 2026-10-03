package config

import (
	"strings"
	"testing"
	"time"
)

func setLocalDefaults(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("SHUTDOWN_TIMEOUT_SEC", "")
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

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.HTTP.Addr != ":8080" {
		t.Fatalf("HTTP.Addr = %q, want :8080", cfg.HTTP.Addr)
	}
	if cfg.HTTP.MaxUploadBytes != 2*1024*1024 {
		t.Fatalf("MaxUploadBytes = %d", cfg.HTTP.MaxUploadBytes)
	}
	if cfg.Shutdown != 15*time.Second {
		t.Fatalf("Shutdown = %s", cfg.Shutdown)
	}
	if cfg.Provider.Vector.Name != VectorPGVector {
		t.Fatalf("Vector = %q", cfg.Provider.Vector.Name)
	}
	if cfg.Provider.OpenAIURL != "https://api.openai.com/v1" {
		t.Fatalf("OpenAIURL = %q", cfg.Provider.OpenAIURL)
	}
	if cfg.Retrieval.MaxQuestionChars != 4000 {
		t.Fatalf("MaxQuestionChars = %d", cfg.Retrieval.MaxQuestionChars)
	}
	if cfg.Observability.MetricsAddr != ":9091" {
		t.Fatalf("MetricsAddr = %q", cfg.Observability.MetricsAddr)
	}
	if cfg.Session.String() != "[redacted]" {
		t.Fatalf("Session.String() = %q", cfg.Session.String())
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

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.Provider.OpenAIURL != "http://localhost:1234/v1" {
		t.Fatalf("OpenAIURL = %q", cfg.Provider.OpenAIURL)
	}
}

func TestLoadInvalidAppEnv(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("APP_ENV", "staging")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for invalid APP_ENV")
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("DATABASE_URL", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error without DATABASE_URL")
	}
	if strings.Contains(err.Error(), "postgres://") {
		t.Fatalf("error leaked connection material: %s", err.Error())
	}
}

func TestLoadPineconeRequiresKeys(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("VECTOR_PROVIDER", "pinecone")
	t.Setenv("PINECONE_API_KEY", "")
	t.Setenv("PINECONE_INDEX", "idx")
	t.Setenv("EMBEDDING_DIMENSION", "1536")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for pinecone without API key")
	}
}

func TestLoadOpenAILLMRequiresKey(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("LLM_PROVIDER", "openai")
	t.Setenv("LLM_MODEL", "gpt-4o-mini")
	t.Setenv("OPENAI_API_KEY", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for openai llm without key")
	}
}

func TestLoadInvalidShutdownTimeout(t *testing.T) {
	setLocalDefaults(t)
	t.Setenv("SHUTDOWN_TIMEOUT_SEC", "0")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for SHUTDOWN_TIMEOUT_SEC=0")
	}
}

func TestRedactedOmitsSecrets(t *testing.T) {
	cfg := Config{
		AppEnv:   "development",
		LogLevel: "info",
		Session:  Secret("session-secret"),
		Database: Database{URL: "postgres://user:supersecret@localhost:5432/ragdesk"},
		Provider: Provider{
			OpenAIKey:    Secret("sk-secret"),
			AnthropicKey: Secret("anthropic-secret"),
			Vector:       Vector{Name: VectorPGVector, PineconeKey: Secret("pinecone-secret")},
			OllamaURL:    "http://ollama:11434",
		},
	}
	redacted := cfg.Redacted()
	for k, v := range redacted {
		s, ok := v.(string)
		if !ok {
			continue
		}
		if strings.Contains(s, "supersecret") || strings.Contains(s, "sk-secret") || strings.Contains(s, "session-secret") || strings.Contains(s, "pinecone-secret") {
			t.Fatalf("redacted field %s leaked secret material: %q", k, s)
		}
	}
	if redacted["session_secret_set"] != true || redacted["openai_key_set"] != true {
		t.Fatalf("expected secret flags to be set: %#v", redacted)
	}
}
