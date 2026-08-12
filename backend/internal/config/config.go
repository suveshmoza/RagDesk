package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Provider name constants.
const (
	VectorPGVector = "pgvector"
	VectorQdrant   = "qdrant"
	VectorPinecone = "pinecone"
	EmbedOllama    = "ollama"
	EmbedOpenAI    = "openai"
	LLMOLllama     = "ollama"
	LLMOpenAI      = "openai"
	LLMAnthropic   = "anthropic"
)

// Config holds process configuration loaded from the environment.
type Config struct {
	AppEnv          string
	HTTPAddr        string
	ShutdownTimeout time.Duration
	LogLevel        string
	DatabaseURL     string
	// ReadyRequireDB controls whether /health/ready requires a live database.
	ReadyRequireDB bool

	SessionSecret string

	VectorProvider     string
	QdrantURL          string
	PineconeAPIKey     string
	PineconeIndex      string
	PineconeNamespace  string
	EmbeddingDimension int

	EmbeddingProvider string
	EmbeddingModel    string
	LLMProvider       string
	LLMModel          string
	OllamaBaseURL     string
	OpenAIAPIKey      string
	AnthropicAPIKey   string

	MaxUploadBytes   int64
	MaxQuestionChars int
	WorkerID         string
}

// Load reads and validates configuration from environment variables.
// Secret values are never included in returned error messages.
func Load() (Config, error) {
	cfg := Config{
		AppEnv:             getenv("APP_ENV", "development"),
		HTTPAddr:           getenv("HTTP_ADDR", ":8080"),
		ShutdownTimeout:    15 * time.Second,
		LogLevel:           getenv("LOG_LEVEL", "info"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		ReadyRequireDB:     getenvBool("READY_REQUIRE_DB", false),
		SessionSecret:      os.Getenv("SESSION_SECRET"),
		VectorProvider:     strings.ToLower(getenv("VECTOR_PROVIDER", VectorPGVector)),
		QdrantURL:          getenv("QDRANT_URL", "http://localhost:6333"),
		PineconeAPIKey:     os.Getenv("PINECONE_API_KEY"),
		PineconeIndex:      os.Getenv("PINECONE_INDEX"),
		PineconeNamespace:  getenv("PINECONE_NAMESPACE", "default"),
		EmbeddingDimension: getenvInt("EMBEDDING_DIMENSION", 0),
		EmbeddingProvider:  strings.ToLower(getenv("EMBEDDING_PROVIDER", EmbedOllama)),
		EmbeddingModel:     getenv("EMBEDDING_MODEL", "nomic-embed-text"),
		LLMProvider:        strings.ToLower(getenv("LLM_PROVIDER", LLMOLllama)),
		LLMModel:           getenv("LLM_MODEL", "llama3.2"),
		OllamaBaseURL:      getenv("OLLAMA_BASE_URL", "http://localhost:11434"),
		OpenAIAPIKey:       os.Getenv("OPENAI_API_KEY"),
		AnthropicAPIKey:    os.Getenv("ANTHROPIC_API_KEY"),
		MaxUploadBytes:     int64(getenvInt("MAX_UPLOAD_BYTES", 2*1024*1024)),
		MaxQuestionChars:   getenvInt("MAX_QUESTION_CHARS", 4000),
		WorkerID:           getenv("WORKER_ID", ""),
	}

	if v := os.Getenv("SHUTDOWN_TIMEOUT_SEC"); v != "" {
		sec, err := strconv.Atoi(v)
		if err != nil || sec <= 0 {
			return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT_SEC must be a positive integer")
		}
		cfg.ShutdownTimeout = time.Duration(sec) * time.Second
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks invariants that do not require network I/O.
func (c Config) Validate() error {
	switch strings.ToLower(c.AppEnv) {
	case "development", "test", "production":
	default:
		return fmt.Errorf("APP_ENV must be one of development, test, production")
	}

	if strings.TrimSpace(c.HTTPAddr) == "" {
		return fmt.Errorf("HTTP_ADDR must not be empty")
	}

	switch strings.ToLower(c.LogLevel) {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error")
	}

	if c.ShutdownTimeout <= 0 {
		return fmt.Errorf("shutdown timeout must be positive")
	}

	if c.MaxUploadBytes <= 0 {
		return fmt.Errorf("MAX_UPLOAD_BYTES must be positive")
	}
	if c.MaxQuestionChars <= 0 {
		return fmt.Errorf("MAX_QUESTION_CHARS must be positive")
	}

	if c.ReadyRequireDB && strings.TrimSpace(c.DatabaseURL) == "" {
		return fmt.Errorf("DATABASE_URL is required when READY_REQUIRE_DB=true")
	}

	if err := c.validateProviders(); err != nil {
		return err
	}
	return nil
}

func (c Config) validateProviders() error {
	switch c.VectorProvider {
	case VectorPGVector:
		if strings.TrimSpace(c.DatabaseURL) == "" {
			return fmt.Errorf("DATABASE_URL is required when VECTOR_PROVIDER=pgvector")
		}
	case VectorQdrant:
		if strings.TrimSpace(c.QdrantURL) == "" {
			return fmt.Errorf("QDRANT_URL is required when VECTOR_PROVIDER=qdrant")
		}
	case VectorPinecone:
		if strings.TrimSpace(c.PineconeAPIKey) == "" {
			return fmt.Errorf("PINECONE_API_KEY is required when VECTOR_PROVIDER=pinecone")
		}
		if strings.TrimSpace(c.PineconeIndex) == "" {
			return fmt.Errorf("PINECONE_INDEX is required when VECTOR_PROVIDER=pinecone")
		}
		if strings.TrimSpace(c.PineconeNamespace) == "" {
			return fmt.Errorf("PINECONE_NAMESPACE is required when VECTOR_PROVIDER=pinecone")
		}
		if c.EmbeddingDimension <= 0 {
			return fmt.Errorf("EMBEDDING_DIMENSION must be > 0 when VECTOR_PROVIDER=pinecone")
		}
	default:
		return fmt.Errorf("VECTOR_PROVIDER must be one of pgvector, qdrant, pinecone")
	}

	switch c.EmbeddingProvider {
	case EmbedOllama:
		if strings.TrimSpace(c.OllamaBaseURL) == "" {
			return fmt.Errorf("OLLAMA_BASE_URL is required when EMBEDDING_PROVIDER=ollama")
		}
		if strings.TrimSpace(c.EmbeddingModel) == "" {
			return fmt.Errorf("EMBEDDING_MODEL is required when EMBEDDING_PROVIDER=ollama")
		}
	case EmbedOpenAI:
		if strings.TrimSpace(c.OpenAIAPIKey) == "" {
			return fmt.Errorf("OPENAI_API_KEY is required when EMBEDDING_PROVIDER=openai")
		}
		if strings.TrimSpace(c.EmbeddingModel) == "" {
			return fmt.Errorf("EMBEDDING_MODEL is required when EMBEDDING_PROVIDER=openai")
		}
	default:
		return fmt.Errorf("EMBEDDING_PROVIDER must be one of ollama, openai")
	}

	switch c.LLMProvider {
	case LLMOLllama:
		if strings.TrimSpace(c.OllamaBaseURL) == "" {
			return fmt.Errorf("OLLAMA_BASE_URL is required when LLM_PROVIDER=ollama")
		}
		if strings.TrimSpace(c.LLMModel) == "" {
			return fmt.Errorf("LLM_MODEL is required when LLM_PROVIDER=ollama")
		}
	case LLMOpenAI:
		if strings.TrimSpace(c.OpenAIAPIKey) == "" {
			return fmt.Errorf("OPENAI_API_KEY is required when LLM_PROVIDER=openai")
		}
		if strings.TrimSpace(c.LLMModel) == "" {
			return fmt.Errorf("LLM_MODEL is required when LLM_PROVIDER=openai")
		}
	case LLMAnthropic:
		if strings.TrimSpace(c.AnthropicAPIKey) == "" {
			return fmt.Errorf("ANTHROPIC_API_KEY is required when LLM_PROVIDER=anthropic")
		}
		if strings.TrimSpace(c.LLMModel) == "" {
			return fmt.Errorf("LLM_MODEL is required when LLM_PROVIDER=anthropic")
		}
	default:
		return fmt.Errorf("LLM_PROVIDER must be one of ollama, openai, anthropic")
	}

	return nil
}

// Redacted returns a copy safe for structured logging (no secret material).
func (c Config) Redacted() map[string]any {
	return map[string]any{
		"app_env":             c.AppEnv,
		"http_addr":           c.HTTPAddr,
		"shutdown_timeout":    c.ShutdownTimeout.String(),
		"log_level":           c.LogLevel,
		"database_url_set":    strings.TrimSpace(c.DatabaseURL) != "",
		"ready_require_db":    c.ReadyRequireDB,
		"session_secret_set":  strings.TrimSpace(c.SessionSecret) != "",
		"vector_provider":     c.VectorProvider,
		"qdrant_url_set":      strings.TrimSpace(c.QdrantURL) != "",
		"pinecone_key_set":    strings.TrimSpace(c.PineconeAPIKey) != "",
		"pinecone_index_set":  strings.TrimSpace(c.PineconeIndex) != "",
		"pinecone_namespace":  c.PineconeNamespace,
		"embedding_dimension": c.EmbeddingDimension,
		"embedding_provider":  c.EmbeddingProvider,
		"embedding_model":     c.EmbeddingModel,
		"llm_provider":        c.LLMProvider,
		"llm_model":           c.LLMModel,
		"ollama_base_url":     c.OllamaBaseURL,
		"openai_key_set":      strings.TrimSpace(c.OpenAIAPIKey) != "",
		"anthropic_key_set":   strings.TrimSpace(c.AnthropicAPIKey) != "",
		"max_upload_bytes":    c.MaxUploadBytes,
		"max_question_chars":  c.MaxQuestionChars,
		"worker_id_set":       strings.TrimSpace(c.WorkerID) != "",
	}
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func getenvInt(key string, fallback int) int {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
