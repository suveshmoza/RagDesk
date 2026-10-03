package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv        string
	LogLevel      string
	Shutdown      time.Duration
	Session       Secret
	Database      Database
	HTTP          HTTP
	Observability Observability
	Provider      Provider
	Ingest        Ingest
	Retrieval     Retrieval
	Generation    Generation
	Dashboard     Dashboard
}

const (
	minSessionSecretLen = 16
)

func Load() (Config, error) {
	shutdown := 15 * time.Second
	if v := os.Getenv("SHUTDOWN_TIMEOUT_SEC"); v != "" {
		sec, err := strconv.Atoi(v)
		if err != nil || sec <= 0 {
			return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT_SEC must be a positive integer")
		}
		shutdown = time.Duration(sec) * time.Second
	}

	cfg := Config{
		AppEnv:        getenv("APP_ENV", "development"),
		LogLevel:      getenv("LOG_LEVEL", "info"),
		Shutdown:      shutdown,
		Session:       Secret(os.Getenv("SESSION_SECRET")),
		Database:      loadDatabase(),
		HTTP:          loadHTTP(),
		Observability: loadObservability(),
		Provider:      loadProvider(),
		Ingest:        loadIngest(),
		Retrieval:     loadRetrieval(),
		Generation:    loadGeneration(),
		Dashboard:     loadDashboard(),
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (cfg Config) Validate() error {
	switch strings.ToLower(cfg.AppEnv) {
	case "development", "test", "production":
	default:
		return fmt.Errorf("APP_ENV must be one of development, test, production")
	}
	switch strings.ToLower(cfg.LogLevel) {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error")
	}
	if cfg.Shutdown <= 0 {
		return fmt.Errorf("shutdown timeout must be positive")
	}
	if !cfg.Session.Set() {
		return fmt.Errorf("SESSION_SECRET is required")
	}
	if len(cfg.Session.Value()) < minSessionSecretLen {
		return fmt.Errorf("SESSION_SECRET must be at least %d characters", minSessionSecretLen)
	}
	if err := cfg.Database.Validate(); err != nil {
		return err
	}
	if err := cfg.HTTP.Validate(); err != nil {
		return err
	}
	if err := cfg.Observability.Validate(); err != nil {
		return err
	}
	if err := cfg.Ingest.Validate(); err != nil {
		return err
	}
	if err := cfg.Retrieval.Validate(); err != nil {
		return err
	}
	if err := cfg.Generation.Validate(); err != nil {
		return err
	}
	if err := cfg.Dashboard.Validate(); err != nil {
		return err
	}
	return cfg.Provider.Validate(cfg.Database.URL)
}

func (cfg Config) Redacted() map[string]any {
	return map[string]any{
		"app_env":                              cfg.AppEnv,
		"log_level":                            cfg.LogLevel,
		"shutdown_timeout":                     cfg.Shutdown.String(),
		"session_secret_set":                   cfg.Session.Set(),
		"database_url_set":                     strings.TrimSpace(cfg.Database.URL) != "",
		"http_addr":                            cfg.HTTP.Addr,
		"max_upload_bytes":                     cfg.HTTP.MaxUploadBytes,
		"metrics_addr":                         cfg.Observability.MetricsAddr,
		"otel_service_name":                    cfg.Observability.ServiceName,
		"otel_endpoint_set":                    strings.TrimSpace(cfg.Observability.Endpoint) != "",
		"vector_provider":                      cfg.Provider.Vector.Name,
		"qdrant_url_set":                       strings.TrimSpace(cfg.Provider.Vector.QdrantURL) != "",
		"pinecone_key_set":                     cfg.Provider.Vector.PineconeKey.Set(),
		"pinecone_index_set":                   strings.TrimSpace(cfg.Provider.Vector.PineconeIndex) != "",
		"pinecone_namespace":                   cfg.Provider.Vector.PineconeNamespace,
		"embedding_dimension":                  cfg.Provider.Vector.Dimension,
		"embedding_provider":                   cfg.Provider.Embedding.Name,
		"embedding_model":                      cfg.Provider.Embedding.Model,
		"llm_provider":                         cfg.Provider.LLM.Name,
		"llm_model":                            cfg.Provider.LLM.Model,
		"ollama_base_url":                      cfg.Provider.OllamaURL,
		"openai_base_url":                      cfg.Provider.OpenAIURL,
		"openai_key_set":                       cfg.Provider.OpenAIKey.Set(),
		"anthropic_key_set":                    cfg.Provider.AnthropicKey.Set(),
		"max_question_chars":                   cfg.Retrieval.MaxQuestionChars,
		"worker_id_set":                        strings.TrimSpace(cfg.Ingest.WorkerID) != "",
		"chunker_version":                      cfg.Ingest.ChunkerVersion,
		"chunk_target_tokens":                  cfg.Ingest.ChunkTargetTokens,
		"chunk_max_tokens":                     cfg.Ingest.ChunkMaxTokens,
		"chunk_overlap_tokens":                 cfg.Ingest.ChunkOverlapTokens,
		"ingest_embed_concurrency":             cfg.Ingest.EmbedConcurrency,
		"reconcile_every":                      cfg.Ingest.ReconcileEvery.String(),
		"reconcile_stuck_deleting_after":       cfg.Ingest.ReconcileStuckDeletingAfter.String(),
		"retrieval_embed_timeout":              cfg.Retrieval.EmbedTimeout.String(),
		"retrieval_top_k":                      cfg.Retrieval.TopK,
		"retrieval_hybrid_rerank":              cfg.Retrieval.HybridRerank,
		"retrieval_hybrid_vector_weight":       cfg.Retrieval.HybridVectorWeight,
		"retrieval_max_context_chunks":         cfg.Retrieval.MaxContextChunks,
		"retrieval_context_token_budget":       cfg.Retrieval.ContextTokenBudget,
		"retrieval_min_vector_score":           cfg.Retrieval.MinVectorScore,
		"prompt_version":                       cfg.Generation.PromptVersion,
		"answerability_min_coverage":           cfg.Generation.AnswerabilityMinCoverage,
		"answerability_min_top_score":          cfg.Generation.AnswerabilityMinTopScore,
		"generation_max_tokens":                cfg.Generation.MaxTokens,
		"dashboard_min_sample":                 cfg.Dashboard.MinSample,
		"dashboard_max_range_days":             cfg.Dashboard.MaxRangeDays,
		"dashboard_low_answerability":          cfg.Dashboard.LowAnswerability,
		"dashboard_cost_prompt_usd_per_1m":     cfg.Dashboard.CostPromptUSDPer1M,
		"dashboard_cost_completion_usd_per_1m": cfg.Dashboard.CostCompletionUSDPer1M,
	}
}
