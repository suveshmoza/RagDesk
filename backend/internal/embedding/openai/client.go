// Package openai implements embedding.Client against an OpenAI-compatible
// embeddings API, including LM Studio's local server.
//
// Locked endpoint: POST {base}/embeddings with JSON {"model","input"} where
// input is a string array. Response field "data" is a list of
// {"index","embedding"}. Vectors are L2-normalized before return.
package openai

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

// Client embeds text via an OpenAI-compatible HTTP API.
type Client struct {
	model      string
	dimensions int
	maxBatch   int
	http       *httpclient.Client
}

// Options configures an OpenAI-compatible embedding client.
type Options struct {
	BaseURL    string
	APIKey     string
	Model      string
	Dimensions int
	MaxBatch   int
	HTTPClient *http.Client
}

// New builds a client. BaseURL should include the /v1 prefix.
func New(opts Options) (*Client, error) {
	base := strings.TrimRight(strings.TrimSpace(opts.BaseURL), "/")
	if base == "" {
		return nil, providers.NewError(providers.KindInvalidRequest, "openai base URL is required")
	}
	if strings.TrimSpace(opts.APIKey) == "" {
		return nil, providers.NewError(providers.KindInvalidRequest, "openai api key is required")
	}
	if strings.TrimSpace(opts.Model) == "" {
		return nil, providers.NewError(providers.KindInvalidRequest, "openai embedding model is required")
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
	headers := make(http.Header)
	headers.Set("Authorization", "Bearer "+strings.TrimSpace(opts.APIKey))
	return &Client{
		model:      opts.Model,
		dimensions: opts.Dimensions,
		maxBatch:   maxBatch,
		http: &httpclient.Client{
			Base:    base,
			Headers: headers,
			HTTP:    hc,
			Name:    "openai",
			MaxBody: 32 << 20,
		},
	}, nil
}

func (c *Client) ModelInfo() embedding.ModelInfo {
	return embedding.ModelInfo{
		Provider:   "openai",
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
		Data []embedItem `json:"data"`
	}
	err := c.http.PostJSON(ctx, "/embeddings", map[string]any{
		"model":      c.model,
		"input":      texts,
		"dimensions": c.dimensions,
	}, &parsed)
	if err != nil {
		return nil, err
	}
	ordered, err := orderEmbeddings(len(texts), parsed.Data)
	if err != nil {
		return nil, err
	}

	out := make([][]float32, len(ordered))
	for i, vec := range ordered {
		if len(vec) != c.dimensions {
			return nil, providers.NewError(providers.KindInvalidRequest, "embedding dimension mismatch")
		}
		out[i] = vecmath.L2Normalize(vec)
	}
	return out, nil
}

type embedItem struct {
	Index     int       `json:"index"`
	Embedding []float32 `json:"embedding"`
}

func orderEmbeddings(n int, data []embedItem) ([][]float32, error) {
	if len(data) != n {
		return nil, providers.Unavailable(fmt.Errorf("embedding count mismatch"))
	}
	out := make([][]float32, n)
	placed := make([]bool, n)
	indexed := true
	for _, item := range data {
		if item.Index < 0 || item.Index >= n || placed[item.Index] {
			indexed = false
			break
		}
		placed[item.Index] = true
		out[item.Index] = item.Embedding
	}
	if indexed {
		return out, nil
	}
	for i, item := range data {
		out[i] = item.Embedding
	}
	return out, nil
}
