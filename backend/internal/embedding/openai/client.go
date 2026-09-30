// Package openai implements embedding.Client against an OpenAI-compatible
// embeddings API, including LM Studio's local server.
//
// Locked endpoint: POST {base}/embeddings with JSON {"model","input"} where
// input is a string array. Response field "data" is a list of
// {"index","embedding"}. Vectors are L2-normalized before return.
package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

const (
	defaultMaxBatch = 8
	defaultTimeout  = 60 * time.Second
)

// Client embeds text via an OpenAI-compatible HTTP API.
type Client struct {
	baseURL    string
	apiKey     string
	model      string
	dimensions int
	maxBatch   int
	http       *http.Client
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
		hc = &http.Client{Timeout: defaultTimeout}
	}
	return &Client{
		baseURL:    base,
		apiKey:     strings.TrimSpace(opts.APIKey),
		model:      opts.Model,
		dimensions: opts.Dimensions,
		maxBatch:   maxBatch,
		http:       hc,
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

	body, err := json.Marshal(map[string]any{
		"model":      c.model,
		"input":      texts,
		"dimensions": c.dimensions,
	})
	if err != nil {
		return nil, providers.InvalidRequest(err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, providers.InvalidRequest(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	res, err := c.http.Do(req)
	if err != nil {
		return nil, mapHTTPErr(err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return nil, providers.Unavailable(err)
	}
	if err := mapStatus(res.StatusCode); err != nil {
		return nil, err
	}

	var parsed struct {
		Data []embedItem `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, providers.Unavailable(fmt.Errorf("decode embeddings"))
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
		out[i] = l2normalize(vec)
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

func l2normalize(v []float32) []float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return v
	}
	inv := float32(1 / math.Sqrt(sum))
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = x * inv
	}
	return out
}
