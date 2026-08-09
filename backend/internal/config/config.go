package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds process configuration loaded from the environment.
type Config struct {
	AppEnv          string
	HTTPAddr        string
	ShutdownTimeout time.Duration
	LogLevel        string
	DatabaseURL     string
	// ReadyRequireDB controls whether /health/ready requires DATABASE_URL to be set.
	// Phase 1 allows starting without a live DB; set READY_REQUIRE_DB=true to enforce.
	ReadyRequireDB bool
}

// Load reads and validates configuration from environment variables.
// Secret values are never included in returned error messages.
func Load() (Config, error) {
	cfg := Config{
		AppEnv:          getenv("APP_ENV", "development"),
		HTTPAddr:        getenv("HTTP_ADDR", ":8080"),
		ShutdownTimeout: 15 * time.Second,
		LogLevel:        getenv("LOG_LEVEL", "info"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		ReadyRequireDB:  getenvBool("READY_REQUIRE_DB", false),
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

	if c.ReadyRequireDB && strings.TrimSpace(c.DatabaseURL) == "" {
		return fmt.Errorf("DATABASE_URL is required when READY_REQUIRE_DB=true")
	}

	return nil
}

// Redacted returns a copy safe for structured logging (no secret material).
func (c Config) Redacted() map[string]any {
	dbSet := strings.TrimSpace(c.DatabaseURL) != ""
	return map[string]any{
		"app_env":          c.AppEnv,
		"http_addr":        c.HTTPAddr,
		"shutdown_timeout": c.ShutdownTimeout.String(),
		"log_level":        c.LogLevel,
		"database_url_set": dbSet,
		"ready_require_db": c.ReadyRequireDB,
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
