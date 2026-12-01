// Package ollama implements embedding.Client against Ollama's HTTP API.
//
// Locked endpoint: POST /api/embed with JSON {"model","input"} where input is a
// string or string array. Response field "embeddings" is [][]float32.
// The legacy POST /api/embeddings endpoint is not used.
package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/vecmath"
)

const (
	defaultMaxBatch = 8
	defaultTimeout  = 60 * time.Second
)

// Client embeds text via Ollama.
type Client struct {
	baseURL    string
	model      string
	dimensions int
	maxBatch   int
	http       *http.Client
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
		hc = &http.Client{Timeout: defaultTimeout}
	}
	return &Client{
		baseURL:    base,
		model:      opts.Model,
		dimensions: opts.Dimensions,
		maxBatch:   maxBatch,
		http:       hc,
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

	body, err := json.Marshal(map[string]any{
		"model": c.model,
		"input": texts,
	})
	if err != nil {
		return nil, providers.InvalidRequest(err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/embed", bytes.NewReader(body))
	if err != nil {
		return nil, providers.InvalidRequest(err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return nil, mapHTTPErr(err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return nil, providers.Unavailable(err)
	}

	if err := providers.FromHTTPStatus(res.StatusCode); err != nil {
		return nil, err
	}

	var parsed struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, providers.Unavailable(fmt.Errorf("decode embeddings"))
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

func mapHTTPErr(err error) error {
	if err == nil {
		return nil
	}
	if errorsIsCanceled(err) {
		return providers.Canceled(err)
	}
	if errorsIsTimeout(err) {
		return providers.Timeout(err)
	}
	return providers.Unavailable(err)
}
