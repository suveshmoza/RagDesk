// Package openai implements llm.Client against an OpenAI-compatible chat
// completions API, including LM Studio's local server.
//
// Locked endpoint: POST {base}/chat/completions.
// Streaming responses are SSE lines prefixed with "data: "; the stream ends
// with "data: [DONE]".
package openai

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

// Client generates text via an OpenAI-compatible HTTP API.
type Client struct {
	baseURL string
	apiKey  string
	model   string
	http    *http.Client
}

// Options configures an OpenAI-compatible generation client.
type Options struct {
	BaseURL    string
	APIKey     string
	Model      string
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
		return nil, providers.NewError(providers.KindInvalidRequest, "openai llm model is required")
	}
	hc := opts.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: defaultTimeout}
	}
	return &Client{
		baseURL: base,
		apiKey:  strings.TrimSpace(opts.APIKey),
		model:   opts.Model,
		http:    hc,
	}, nil
}

func (c *Client) ModelInfo() llm.ModelInfo {
	return llm.ModelInfo{Provider: "openai", Model: c.model}
}

func (c *Client) Generate(ctx context.Context, req llm.GenerateRequest) (llm.GenerateResult, error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return llm.GenerateResult{}, providers.NewError(providers.KindInvalidRequest, "prompt is required")
	}

	body, err := json.Marshal(chatBody(c.model, req, false))
	if err != nil {
		return llm.GenerateResult{}, providers.InvalidRequest(err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return llm.GenerateResult{}, providers.InvalidRequest(err)
	}
	c.setHeaders(httpReq)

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

	var parsed chatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return llm.GenerateResult{}, providers.Unavailable(fmt.Errorf("decode generate"))
	}
	if len(parsed.Choices) == 0 {
		return llm.GenerateResult{}, providers.Unavailable(fmt.Errorf("empty completion"))
	}
	return llm.GenerateResult{
		Text: parsed.Choices[0].Message.Content,
		Usage: llm.Usage{
			PromptTokens:     parsed.Usage.PromptTokens,
			CompletionTokens: parsed.Usage.CompletionTokens,
		},
	}, nil
}

func (c *Client) Stream(ctx context.Context, req llm.GenerateRequest) (<-chan llm.StreamEvent, error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return nil, providers.NewError(providers.KindInvalidRequest, "prompt is required")
	}

	body, err := json.Marshal(chatBody(c.model, req, true))
	if err != nil {
		return nil, providers.InvalidRequest(err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, providers.InvalidRequest(err)
	}
	c.setHeaders(httpReq)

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
			payload, ok := sseData(scanner.Bytes())
			if !ok {
				continue
			}
			if payload == "[DONE]" {
				ch <- llm.StreamEvent{Done: &usage}
				return
			}
			var chunk chatChunk
			if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
				ch <- llm.StreamEvent{Err: providers.Unavailable(fmt.Errorf("decode stream"))}
				return
			}
			if chunk.Usage != nil {
				usage = llm.Usage{
					PromptTokens:     chunk.Usage.PromptTokens,
					CompletionTokens: chunk.Usage.CompletionTokens,
				}
			}
			if len(chunk.Choices) == 0 {
				continue
			}
			tok := chunk.Choices[0].Delta.Content
			if tok == "" {
				continue
			}
			ch <- llm.StreamEvent{Token: &tok}
		}
		if err := scanner.Err(); err != nil {
			ch <- llm.StreamEvent{Err: mapTransportErr(err)}
			return
		}
		ch <- llm.StreamEvent{Done: &usage}
	}()
	return ch, nil
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

type chatChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

func chatBody(model string, req llm.GenerateRequest, stream bool) map[string]any {
	messages := make([]chatMessage, 0, 2)
	if strings.TrimSpace(req.System) != "" {
		messages = append(messages, chatMessage{Role: "system", Content: req.System})
	}
	messages = append(messages, chatMessage{Role: "user", Content: req.Prompt})
	body := map[string]any{
		"model":    model,
		"messages": messages,
		"stream":   stream,
	}
	if req.MaxTokens > 0 {
		body["max_tokens"] = req.MaxTokens
	}
	return body
}

func sseData(line []byte) (string, bool) {
	s := strings.TrimSpace(string(line))
	if s == "" || strings.HasPrefix(s, ":") || !strings.HasPrefix(s, "data:") {
		return "", false
	}
	return strings.TrimSpace(strings.TrimPrefix(s, "data:")), true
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
		return providers.Unavailable(fmt.Errorf("openai status %d", code))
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
