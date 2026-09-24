package fake

import (
	"context"
	"strings"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

const (
	scriptTimeout           = "SCRIPT:timeout"
	scriptRefuse            = "SCRIPT:refuse"
	scriptMalformedCitation = "SCRIPT:malformed_citation"
	scriptStreamFail        = "SCRIPT:stream_fail"
	scriptStreamOK          = "SCRIPT:stream_ok"
)

// Client is a scripted llm.Client for deterministic tests.
type Client struct {
	info         llm.ModelInfo
	defaultText  string
	defaultUsage llm.Usage
}

type Options struct {
	Provider    string
	Model       string
	DefaultText string
}

func New(opts Options) *Client {
	if opts.Provider == "" {
		opts.Provider = "fake"
	}
	if opts.Model == "" {
		opts.Model = "script"
	}
	if opts.DefaultText == "" {
		opts.DefaultText = "default fake answer"
	}
	return &Client{
		info:        llm.ModelInfo{Provider: opts.Provider, Model: opts.Model},
		defaultText: opts.DefaultText,
		defaultUsage: llm.Usage{
			PromptTokens:     3,
			CompletionTokens: 5,
		},
	}
}

func (c *Client) ModelInfo() llm.ModelInfo { return c.info }

func (c *Client) Generate(ctx context.Context, req llm.GenerateRequest) (llm.GenerateResult, error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return llm.GenerateResult{}, providers.NewError(providers.KindInvalidRequest, "prompt is required")
	}
	text, usage, err := c.resolve(ctx, req.Prompt)
	if err != nil {
		return llm.GenerateResult{}, err
	}
	return llm.GenerateResult{Text: text, Usage: usage}, nil
}

func (c *Client) Stream(ctx context.Context, req llm.GenerateRequest) (<-chan llm.StreamEvent, error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return nil, providers.NewError(providers.KindInvalidRequest, "prompt is required")
	}
	ch := make(chan llm.StreamEvent, 8)
	go func() {
		defer close(ch)
		prompt := req.Prompt
		switch scriptMarker(prompt) {
		case scriptTimeout:
			<-ctx.Done()
			ch <- llm.StreamEvent{Err: providers.Canceled(ctx.Err())}
			return
		case scriptStreamFail:
			tok1, tok2 := "one", "two"
			ch <- llm.StreamEvent{Token: &tok1}
			ch <- llm.StreamEvent{Token: &tok2}
			ch <- llm.StreamEvent{Err: providers.NewError(providers.KindUnavailable, "scripted stream failure")}
			return
		case scriptStreamOK:
			for _, tok := range []string{"hello", " ", "world"} {
				if err := ctx.Err(); err != nil {
					ch <- llm.StreamEvent{Err: providers.Canceled(err)}
					return
				}
				t := tok
				ch <- llm.StreamEvent{Token: &t}
			}
			usage := c.defaultUsage
			ch <- llm.StreamEvent{Done: &usage}
			return
		default:
			text, usage, err := c.resolve(ctx, prompt)
			if err != nil {
				ch <- llm.StreamEvent{Err: err}
				return
			}
			for _, r := range []rune(text) {
				tok := string(r)
				ch <- llm.StreamEvent{Token: &tok}
			}
			ch <- llm.StreamEvent{Done: &usage}
		}
	}()
	return ch, nil
}

func (c *Client) resolve(ctx context.Context, prompt string) (string, llm.Usage, error) {
	switch scriptMarker(prompt) {
	case scriptTimeout:
		select {
		case <-ctx.Done():
			return "", llm.Usage{}, providers.Timeout(ctx.Err())
		case <-time.After(30 * time.Second):
			return "", llm.Usage{}, providers.Timeout(context.DeadlineExceeded)
		}
	case scriptRefuse:
		return "I cannot help with that.", c.defaultUsage, nil
	case scriptMalformedCitation:
		return "See [chunk_not_a_uuid] for details.", c.defaultUsage, nil
	case scriptStreamFail:
		return "partial", c.defaultUsage, nil
	case scriptStreamOK:
		return "hello world", c.defaultUsage, nil
	default:
		return c.defaultText, c.defaultUsage, nil
	}
}

// scriptMarker finds SCRIPT:* directives anywhere in the prompt so assembled
// grounded prompts (question embedded mid-template) still drive test scripts.
func scriptMarker(prompt string) string {
	for _, s := range []string{
		scriptTimeout,
		scriptRefuse,
		scriptMalformedCitation,
		scriptStreamFail,
		scriptStreamOK,
	} {
		if strings.Contains(prompt, s) {
			return s
		}
	}
	return ""
}
