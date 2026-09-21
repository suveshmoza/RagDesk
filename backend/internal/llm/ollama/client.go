// Package ollama implements llm.Client against Ollama's HTTP generate API.
//
// Locked endpoint: POST /api/generate with stream=false|true.
// Streaming responses are NDJSON lines; the final line has done=true.
package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

const defaultTimeout = 120 * time.Second

type Client struct {
	baseURL string
	model   string
	http    *http.Client
}

type Options struct {
	BaseURL    string
	Model      string
	HTTPClient *http.Client
}

func New(opts Options) (*Client, error) {
	base := strings.TrimRight(strings.TrimSpace(opts.BaseURL), "/")
	if base == "" {
		return nil, providers.NewError(providers.KindInvalidRequest, "ollama base URL is required")
	}
	if strings.TrimSpace(opts.Model) == "" {
		return nil, providers.NewError(providers.KindInvalidRequest, "ollama llm model is required")
	}
	hc := opts.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: defaultTimeout}
	}
	return &Client{baseURL: base, model: opts.Model, http: hc}, nil
}

func (c *Client) ModelInfo() llm.ModelInfo {
	return llm.ModelInfo{Provider: "ollama", Model: c.model}
}

func (c *Client) Generate(ctx context.Context, req llm.GenerateRequest) (llm.GenerateResult, error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return llm.GenerateResult{}, providers.NewError(providers.KindInvalidRequest, "prompt is required")
	}

	payload := generateBody(c.model, req, false)
	body, err := json.Marshal(payload)
	if err != nil {
		return llm.GenerateResult{}, providers.InvalidRequest(err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return llm.GenerateResult{}, providers.InvalidRequest(err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(httpReq)
	if err != nil {
		return llm.GenerateResult{}, mapTransportErr(err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return llm.GenerateResult{}, providers.Unavailable(err)
	}
	if err := mapStatus(res.StatusCode); err != nil {
		return llm.GenerateResult{}, err
	}

	var parsed generateResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return llm.GenerateResult{}, providers.Unavailable(fmt.Errorf("decode generate"))
	}
	return llm.GenerateResult{
		Text: parsed.Response,
		Usage: llm.Usage{
			PromptTokens:     parsed.PromptEvalCount,
			CompletionTokens: parsed.EvalCount,
		},
	}, nil
}

func (c *Client) Stream(ctx context.Context, req llm.GenerateRequest) (<-chan llm.StreamEvent, error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return nil, providers.NewError(providers.KindInvalidRequest, "prompt is required")
	}

	payload := generateBody(c.model, req, true)
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, providers.InvalidRequest(err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return nil, providers.InvalidRequest(err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(httpReq)
	if err != nil {
		return nil, mapTransportErr(err)
	}
	if err := mapStatus(res.StatusCode); err != nil {
		res.Body.Close()
		return nil, err
	}

	ch := make(chan llm.StreamEvent, 16)
	go func() {
		defer close(ch)
		defer res.Body.Close()

		scanner := bufio.NewScanner(res.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		var usage llm.Usage
		for scanner.Scan() {
			if err := ctx.Err(); err != nil {
				ch <- llm.StreamEvent{Err: mapTransportErr(err)}
				return
			}
			line := scanner.Bytes()
			if len(bytes.TrimSpace(line)) == 0 {
				continue
			}
			var parsed generateResponse
			if err := json.Unmarshal(line, &parsed); err != nil {
				ch <- llm.StreamEvent{Err: providers.Unavailable(fmt.Errorf("decode stream"))}
				return
			}
			if parsed.Response != "" {
				tok := parsed.Response
				ch <- llm.StreamEvent{Token: &tok}
			}
			if parsed.Done {
				usage = llm.Usage{
					PromptTokens:     parsed.PromptEvalCount,
					CompletionTokens: parsed.EvalCount,
				}
				ch <- llm.StreamEvent{Done: &usage}
				return
			}
		}
		if err := scanner.Err(); err != nil {
			ch <- llm.StreamEvent{Err: mapTransportErr(err)}
			return
		}
		ch <- llm.StreamEvent{Done: &usage}
	}()
	return ch, nil
}

type generateResponse struct {
	Response        string `json:"response"`
	Done            bool   `json:"done"`
	PromptEvalCount int    `json:"prompt_eval_count"`
	EvalCount       int    `json:"eval_count"`
}

func generateBody(model string, req llm.GenerateRequest, stream bool) map[string]any {
	prompt := req.Prompt
	if req.System != "" {
		prompt = req.System + "\n\n" + req.Prompt
	}
	body := map[string]any{
		"model":  model,
		"prompt": prompt,
		"stream": stream,
	}
	if req.MaxTokens > 0 {
		body["options"] = map[string]any{"num_predict": req.MaxTokens}
	}
	return body
}

func mapStatus(code int) error {
	switch {
	case code == http.StatusNotFound:
		return providers.Unavailable(fmt.Errorf("model not available"))
	case code == http.StatusTooManyRequests:
		return providers.RateLimit(fmt.Errorf("rate limited"))
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		return providers.Auth(fmt.Errorf("unauthorized"))
	case code < 200 || code >= 300:
		return providers.Unavailable(fmt.Errorf("ollama status %d", code))
	default:
		return nil
	}
}

func mapTransportErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return providers.Canceled(err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return providers.Timeout(err)
	}
	return providers.Unavailable(err)
}
