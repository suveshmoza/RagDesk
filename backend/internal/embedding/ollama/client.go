// Package ollama implements embedding.Client against Ollama's HTTP API.
//
// Locked endpoint: POST /api/embed with JSON {"model","input"} where input is a
// string or string array. Response field "embeddings" is [][]float32.
// The legacy POST /api/embeddings endpoint is not used.
package ollama

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/providers/httpclient"
	"github.com/suveshmoza/ragdesk/backend/internal/vecmath"
)

const (
	defaultMaxBatch = 8
	defaultTimeout  = 60 * time.Second
)

// Client embeds text via Ollama.
type Client struct {
	model      string
	dimensions int
	maxBatch   int
	http       *httpclient.Client
}

type Options struct {
	BaseURL    string
	Model      string
	Dimensions int
	MaxBatch   int
	HTTPClient *http.Client
}

func New(opts Options) (*Client, error) {
	base := strings.TrimRight(strings.TrimSpace(opts.BaseURL), "/")
	if base == "" {
		return nil, providers.NewError(providers.KindInvalidRequest, "ollama base URL is required")
	}
	if strings.TrimSpace(opts.Model) == "" {
		return nil, providers.NewError(providers.KindInvalidRequest, "ollama embedding model is required")
	}
	if opts.Dimensions <= 0 {
		return nil, providers.NewError(providers.KindInvalidRequest, "embedding dimensions must be > 0")
	}
	maxBatch := opts.MaxBatch
	if maxBatch <= 0 {
		maxBatch = defaultMaxBatch
	}
	hc := opts.HTTPClient
	if hc == nil {
		hc = httpclient.NewHTTP(defaultTimeout)
	}
	return &Client{
		model:      opts.Model,
		dimensions: opts.Dimensions,
		maxBatch:   maxBatch,
		http: &httpclient.Client{
			Base:    base,
			HTTP:    hc,
			Name:    "ollama",
			MaxBody: 32 << 20,
		},
	}, nil
}

func (c *Client) ModelInfo() embedding.ModelInfo {
	return embedding.ModelInfo{
		Provider:   "ollama",
		Model:      c.model,
		Dimensions: c.dimensions,
		MaxBatch:   c.maxBatch,
	}
}

func (c *Client) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, providers.NewError(providers.KindInvalidRequest, "texts must not be empty")
	}
	for _, t := range texts {
		if t == "" {
			return nil, providers.NewError(providers.KindInvalidRequest, "empty text is not allowed")
		}
	}
	if len(texts) > c.maxBatch {
		return nil, providers.NewError(providers.KindInvalidRequest, "batch exceeds max batch size")
	}

	var parsed struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	err := c.http.PostJSON(ctx, "/api/embed", map[string]any{
		"model": c.model,
		"input": texts,
	}, &parsed)
	if err != nil {
		return nil, err
	}
	if len(parsed.Embeddings) != len(texts) {
		return nil, providers.Unavailable(fmt.Errorf("embedding count mismatch"))
	}

	out := make([][]float32, len(parsed.Embeddings))
	for i, vec := range parsed.Embeddings {
		if len(vec) != c.dimensions {
			return nil, providers.NewError(providers.KindInvalidRequest, "embedding dimension mismatch")
		}
		out[i] = vecmath.L2Normalize(vec)
	}
	return out, nil
}
