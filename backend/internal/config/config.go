package config

import (
	"fmt"
	"os"
	"regexp"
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
	MetricsAddr     string
	OTELServiceName string
	OTELEndpoint    string
	DatabaseURL     string
	// ReadyRequireDB controls whether /health/ready requires a live database.
	ReadyRequireDB bool
	// ReadyRequireProviders probes embedding/vector during CheckCompatibility.
	ReadyRequireProviders bool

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
	OpenAIBaseURL     string
	OpenAIAPIKey      string
	AnthropicAPIKey   string

	MaxUploadBytes   int64
	MaxQuestionChars int
	WorkerID         string

	ChunkerVersion              string
	ChunkTargetTokens           int
	ChunkMaxTokens              int
	ChunkOverlapTokens          int
	IngestEmbedConcurrency      int
	ReconcileEvery              time.Duration
	ReconcileStuckDeletingAfter time.Duration

	RetrievalEmbedTimeout       time.Duration
	RetrievalTopK               int
	RetrievalHybridRerank       bool
	RetrievalHybridVectorWeight float64
	RetrievalMaxContextChunks   int
	RetrievalContextTokenBudget int
	RetrievalMinVectorScore     float64

	PromptVersion            string
	AnswerabilityMinCoverage float64
	AnswerabilityMinTopScore float64
	GenerationMaxTokens      int

	// Dashboard aggregation (live product analytics; excludes origin=eval).
	DashboardMinSample              int
	DashboardMaxRangeDays           int
	DashboardLowAnswerability       float64
	DashboardCostPromptUSDPer1M     float64
	DashboardCostCompletionUSDPer1M float64
}

// BootstrapConfig holds one-time admin bootstrap settings from the environment.
type BootstrapConfig struct {
	DatabaseURL   string
	SessionSecret string
	Token         string
	OrgSlug       string
	OrgName       string
	AdminEmail    string
	AdminPassword string
}

const (
	minSessionSecretLen     = 16
	minBootstrapTokenLen    = 16
	minBootstrapPasswordLen = 12
)

var bootstrapSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Load reads and validates configuration from environment variables.
// Secret values are never included in returned error messages.
func Load() (Config, error) {
	cfg := Config{
		AppEnv:                getenv("APP_ENV", "development"),
		HTTPAddr:              getenv("HTTP_ADDR", ":8080"),
		ShutdownTimeout:       15 * time.Second,
		LogLevel:              getenv("LOG_LEVEL", "info"),
		MetricsAddr:           getenv("METRICS_ADDR", ":9091"),
		OTELServiceName:       getenv("OTEL_SERVICE_NAME", "ragdesk"),
		OTELEndpoint:          os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
		DatabaseURL:           os.Getenv("DATABASE_URL"),
		ReadyRequireDB:        getenvBool("READY_REQUIRE_DB", false),
		ReadyRequireProviders: getenvBool("READY_REQUIRE_PROVIDERS", false),
		SessionSecret:         os.Getenv("SESSION_SECRET"),
		VectorProvider:        strings.ToLower(getenv("VECTOR_PROVIDER", VectorPGVector)),
		QdrantURL:             getenv("QDRANT_URL", "http://localhost:6333"),
		PineconeAPIKey:        os.Getenv("PINECONE_API_KEY"),
		PineconeIndex:         os.Getenv("PINECONE_INDEX"),
		PineconeNamespace:     getenv("PINECONE_NAMESPACE", "default"),
		EmbeddingDimension:    getenvInt("EMBEDDING_DIMENSION", 0),
		EmbeddingProvider:     strings.ToLower(getenv("EMBEDDING_PROVIDER", EmbedOllama)),
		EmbeddingModel:        getenv("EMBEDDING_MODEL", "nomic-embed-text"),
		LLMProvider:           strings.ToLower(getenv("LLM_PROVIDER", LLMOLllama)),
		LLMModel:              getenv("LLM_MODEL", "llama3.2"),
		OllamaBaseURL:         getenv("OLLAMA_BASE_URL", "http://localhost:11434"),
		OpenAIBaseURL:         getenv("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		OpenAIAPIKey:          os.Getenv("OPENAI_API_KEY"),
		AnthropicAPIKey:       os.Getenv("ANTHROPIC_API_KEY"),
		MaxUploadBytes:        int64(getenvInt("MAX_UPLOAD_BYTES", 2*1024*1024)),
		MaxQuestionChars:      getenvInt("MAX_QUESTION_CHARS", 4000),
		WorkerID:              getenv("WORKER_ID", ""),

		ChunkerVersion:              getenv("CHUNKER_VERSION", "heading-v1"),
		ChunkTargetTokens:           getenvInt("CHUNK_TARGET_TOKENS", 512),
		ChunkMaxTokens:              getenvInt("CHUNK_MAX_TOKENS", 768),
		ChunkOverlapTokens:          getenvInt("CHUNK_OVERLAP_TOKENS", 50),
		IngestEmbedConcurrency:      getenvInt("INGEST_EMBED_CONCURRENCY", 2),
		ReconcileEvery:              time.Duration(getenvInt("RECONCILE_EVERY_SEC", 30)) * time.Second,
		ReconcileStuckDeletingAfter: time.Duration(getenvInt("RECONCILE_STUCK_DELETING_MIN", 10)) * time.Minute,
		RetrievalEmbedTimeout:       time.Duration(getenvInt("RETRIEVAL_EMBED_TIMEOUT_SEC", 30)) * time.Second,
		RetrievalTopK:               getenvInt("RETRIEVAL_TOP_K", 8),
		RetrievalHybridRerank:       getenvBool("RETRIEVAL_HYBRID_RERANK", false),
		RetrievalHybridVectorWeight: getenvFloat("RETRIEVAL_HYBRID_VECTOR_WEIGHT", 0.7),
		RetrievalMaxContextChunks:   getenvInt("RETRIEVAL_MAX_CONTEXT_CHUNKS", 6),
		RetrievalContextTokenBudget: getenvInt("RETRIEVAL_CONTEXT_TOKEN_BUDGET", 3000),
		RetrievalMinVectorScore:     getenvFloat("RETRIEVAL_MIN_VECTOR_SCORE", 0),

		PromptVersion:            getenv("PROMPT_VERSION", "grounded-v1"),
		AnswerabilityMinCoverage: getenvFloat("ANSWERABILITY_MIN_COVERAGE", 0.15),
		AnswerabilityMinTopScore: getenvFloat("ANSWERABILITY_MIN_TOP_SCORE", 0.25),
		GenerationMaxTokens:      getenvInt("GENERATION_MAX_TOKENS", 1024),

		DashboardMinSample:              getenvInt("DASHBOARD_MIN_SAMPLE", 10),
		DashboardMaxRangeDays:           getenvInt("DASHBOARD_MAX_RANGE_DAYS", 90),
		DashboardLowAnswerability:       getenvFloat("DASHBOARD_LOW_ANSWERABILITY", 0.35),
		DashboardCostPromptUSDPer1M:     getenvFloat("DASHBOARD_COST_PROMPT_USD_PER_1M", 0),
		DashboardCostCompletionUSDPer1M: getenvFloat("DASHBOARD_COST_COMPLETION_USD_PER_1M", 0),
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

// LoadBootstrap reads bootstrap CLI configuration from the environment.
func LoadBootstrap() (BootstrapConfig, error) {
	cfg := BootstrapConfig{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		SessionSecret: os.Getenv("SESSION_SECRET"),
		Token:         os.Getenv("BOOTSTRAP_TOKEN"),
		OrgSlug:       os.Getenv("BOOTSTRAP_ORG_SLUG"),
		OrgName:       os.Getenv("BOOTSTRAP_ORG_NAME"),
		AdminEmail:    os.Getenv("BOOTSTRAP_ADMIN_EMAIL"),
		AdminPassword: os.Getenv("BOOTSTRAP_ADMIN_PASSWORD"),
	}
	if err := cfg.Validate(); err != nil {
		return BootstrapConfig{}, err
	}
	return cfg, nil
}

// Validate checks bootstrap invariants. Secrets are never included in errors.
func (c BootstrapConfig) Validate() error {
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if strings.TrimSpace(c.SessionSecret) == "" {
		return fmt.Errorf("SESSION_SECRET is required")
	}
	if len(c.SessionSecret) < minSessionSecretLen {
		return fmt.Errorf("SESSION_SECRET must be at least %d characters", minSessionSecretLen)
	}
	if strings.TrimSpace(c.Token) == "" {
		return fmt.Errorf("BOOTSTRAP_TOKEN is required")
	}
	if len(c.Token) < minBootstrapTokenLen {
		return fmt.Errorf("BOOTSTRAP_TOKEN must be at least %d characters", minBootstrapTokenLen)
	}
	if strings.TrimSpace(c.OrgSlug) == "" {
		return fmt.Errorf("BOOTSTRAP_ORG_SLUG is required")
	}
	if !bootstrapSlugPattern.MatchString(c.OrgSlug) {
		return fmt.Errorf("BOOTSTRAP_ORG_SLUG must be lowercase letters, digits, and hyphens")
	}
	if strings.TrimSpace(c.OrgName) == "" {
		return fmt.Errorf("BOOTSTRAP_ORG_NAME is required")
	}
	email := strings.TrimSpace(c.AdminEmail)
	if email == "" || !strings.Contains(email, "@") {
		return fmt.Errorf("BOOTSTRAP_ADMIN_EMAIL must be a valid email")
	}
	if len(c.AdminPassword) < minBootstrapPasswordLen {
		return fmt.Errorf("BOOTSTRAP_ADMIN_PASSWORD must be at least %d characters", minBootstrapPasswordLen)
	}
	return nil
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

	if strings.TrimSpace(c.MetricsAddr) == "" {
		return fmt.Errorf("METRICS_ADDR must not be empty")
	}
	if strings.TrimSpace(c.OTELServiceName) == "" {
		return fmt.Errorf("OTEL_SERVICE_NAME must not be empty")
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
	if c.ChunkTargetTokens <= 0 {
		return fmt.Errorf("CHUNK_TARGET_TOKENS must be positive")
	}
	if c.ChunkMaxTokens <= 0 {
		return fmt.Errorf("CHUNK_MAX_TOKENS must be positive")
	}
	if c.ChunkOverlapTokens < 0 {
		return fmt.Errorf("CHUNK_OVERLAP_TOKENS must be >= 0")
	}
	if c.IngestEmbedConcurrency <= 0 {
		return fmt.Errorf("INGEST_EMBED_CONCURRENCY must be positive")
	}
	if c.ReconcileEvery <= 0 {
		return fmt.Errorf("RECONCILE_EVERY_SEC must be positive")
	}
	if c.ReconcileStuckDeletingAfter <= 0 {
		return fmt.Errorf("RECONCILE_STUCK_DELETING_MIN must be positive")
	}
	if c.RetrievalEmbedTimeout <= 0 {
		return fmt.Errorf("RETRIEVAL_EMBED_TIMEOUT_SEC must be positive")
	}
	if c.RetrievalTopK <= 0 {
		return fmt.Errorf("RETRIEVAL_TOP_K must be positive")
	}
	if c.RetrievalHybridVectorWeight < 0 || c.RetrievalHybridVectorWeight > 1 {
		return fmt.Errorf("RETRIEVAL_HYBRID_VECTOR_WEIGHT must be between 0 and 1")
	}
	if c.RetrievalMaxContextChunks <= 0 {
		return fmt.Errorf("RETRIEVAL_MAX_CONTEXT_CHUNKS must be positive")
	}
	if c.RetrievalContextTokenBudget <= 0 {
		return fmt.Errorf("RETRIEVAL_CONTEXT_TOKEN_BUDGET must be positive")
	}
	if c.RetrievalMinVectorScore < 0 {
		return fmt.Errorf("RETRIEVAL_MIN_VECTOR_SCORE must be >= 0")
	}
	if strings.TrimSpace(c.PromptVersion) == "" {
		return fmt.Errorf("PROMPT_VERSION must not be empty")
	}
	if c.AnswerabilityMinCoverage < 0 || c.AnswerabilityMinCoverage > 1 {
		return fmt.Errorf("ANSWERABILITY_MIN_COVERAGE must be between 0 and 1")
	}
	if c.AnswerabilityMinTopScore < 0 || c.AnswerabilityMinTopScore > 1 {
		return fmt.Errorf("ANSWERABILITY_MIN_TOP_SCORE must be between 0 and 1")
	}
	if c.GenerationMaxTokens <= 0 {
		return fmt.Errorf("GENERATION_MAX_TOKENS must be positive")
	}
	if c.DashboardMinSample < 1 {
		return fmt.Errorf("DASHBOARD_MIN_SAMPLE must be >= 1")
	}
	if c.DashboardMaxRangeDays < 1 || c.DashboardMaxRangeDays > 366 {
		return fmt.Errorf("DASHBOARD_MAX_RANGE_DAYS must be between 1 and 366")
	}
	if c.DashboardLowAnswerability < 0 || c.DashboardLowAnswerability > 1 {
		return fmt.Errorf("DASHBOARD_LOW_ANSWERABILITY must be between 0 and 1")
	}
	if c.DashboardCostPromptUSDPer1M < 0 || c.DashboardCostCompletionUSDPer1M < 0 {
		return fmt.Errorf("dashboard cost rates must be >= 0")
	}
	if strings.TrimSpace(c.ChunkerVersion) == "" {
		return fmt.Errorf("CHUNKER_VERSION must not be empty")
	}

	if strings.TrimSpace(c.SessionSecret) == "" {
		return fmt.Errorf("SESSION_SECRET is required")
	}
	if len(c.SessionSecret) < minSessionSecretLen {
		return fmt.Errorf("SESSION_SECRET must be at least %d characters", minSessionSecretLen)
	}

	if c.ReadyRequireDB && strings.TrimSpace(c.DatabaseURL) == "" {
		return fmt.Errorf("DATABASE_URL is required when READY_REQUIRE_DB=true")
	}

	if c.VectorProvider == VectorPGVector && c.EmbeddingDimension > 0 && c.EmbeddingDimension != 768 {
		return fmt.Errorf("EMBEDDING_DIMENSION must be 768 when VECTOR_PROVIDER=pgvector")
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
		if strings.TrimSpace(c.OpenAIBaseURL) == "" {
			return fmt.Errorf("OPENAI_BASE_URL is required when EMBEDDING_PROVIDER=openai")
		}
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
		if strings.TrimSpace(c.OpenAIBaseURL) == "" {
			return fmt.Errorf("OPENAI_BASE_URL is required when LLM_PROVIDER=openai")
		}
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
		"app_env":                              c.AppEnv,
		"http_addr":                            c.HTTPAddr,
		"shutdown_timeout":                     c.ShutdownTimeout.String(),
		"log_level":                            c.LogLevel,
		"metrics_addr":                         c.MetricsAddr,
		"otel_service_name":                    c.OTELServiceName,
		"otel_endpoint_set":                    strings.TrimSpace(c.OTELEndpoint) != "",
		"database_url_set":                     strings.TrimSpace(c.DatabaseURL) != "",
		"ready_require_db":                     c.ReadyRequireDB,
		"ready_require_providers":              c.ReadyRequireProviders,
		"session_secret_set":                   strings.TrimSpace(c.SessionSecret) != "",
		"vector_provider":                      c.VectorProvider,
		"qdrant_url_set":                       strings.TrimSpace(c.QdrantURL) != "",
		"pinecone_key_set":                     strings.TrimSpace(c.PineconeAPIKey) != "",
		"pinecone_index_set":                   strings.TrimSpace(c.PineconeIndex) != "",
		"pinecone_namespace":                   c.PineconeNamespace,
		"embedding_dimension":                  c.EmbeddingDimension,
		"embedding_provider":                   c.EmbeddingProvider,
		"embedding_model":                      c.EmbeddingModel,
		"llm_provider":                         c.LLMProvider,
		"llm_model":                            c.LLMModel,
		"ollama_base_url":                      c.OllamaBaseURL,
		"openai_base_url":                      c.OpenAIBaseURL,
		"openai_key_set":                       strings.TrimSpace(c.OpenAIAPIKey) != "",
		"anthropic_key_set":                    strings.TrimSpace(c.AnthropicAPIKey) != "",
		"max_upload_bytes":                     c.MaxUploadBytes,
		"max_question_chars":                   c.MaxQuestionChars,
		"worker_id_set":                        strings.TrimSpace(c.WorkerID) != "",
		"chunker_version":                      c.ChunkerVersion,
		"chunk_target_tokens":                  c.ChunkTargetTokens,
		"chunk_max_tokens":                     c.ChunkMaxTokens,
		"chunk_overlap_tokens":                 c.ChunkOverlapTokens,
		"ingest_embed_concurrency":             c.IngestEmbedConcurrency,
		"reconcile_every":                      c.ReconcileEvery.String(),
		"reconcile_stuck_deleting_after":       c.ReconcileStuckDeletingAfter.String(),
		"retrieval_embed_timeout":              c.RetrievalEmbedTimeout.String(),
		"retrieval_top_k":                      c.RetrievalTopK,
		"retrieval_hybrid_rerank":              c.RetrievalHybridRerank,
		"retrieval_hybrid_vector_weight":       c.RetrievalHybridVectorWeight,
		"retrieval_max_context_chunks":         c.RetrievalMaxContextChunks,
		"retrieval_context_token_budget":       c.RetrievalContextTokenBudget,
		"retrieval_min_vector_score":           c.RetrievalMinVectorScore,
		"prompt_version":                       c.PromptVersion,
		"answerability_min_coverage":           c.AnswerabilityMinCoverage,
		"answerability_min_top_score":          c.AnswerabilityMinTopScore,
		"generation_max_tokens":                c.GenerationMaxTokens,
		"dashboard_min_sample":                 c.DashboardMinSample,
		"dashboard_max_range_days":             c.DashboardMaxRangeDays,
		"dashboard_low_answerability":          c.DashboardLowAnswerability,
		"dashboard_cost_prompt_usd_per_1m":     c.DashboardCostPromptUSDPer1M,
		"dashboard_cost_completion_usd_per_1m": c.DashboardCostCompletionUSDPer1M,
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

func getenvFloat(key string, fallback float64) float64 {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return fallback
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return n
}
