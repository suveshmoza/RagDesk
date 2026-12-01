package llm

import (
	"context"
	"iter"
)

type ModelInfo struct {
	Provider string
	Model    string
}

type GenerateRequest struct {
	System    string
	Prompt    string
	MaxTokens int
}

type Usage struct {
	PromptTokens     int
	CompletionTokens int
}

type GenerateResult struct {
	Text  string
	Usage Usage
}

// StreamEvent is one pull from Stream. Errors are carried by iter.Seq2, not this value.
type StreamEvent struct {
	Token *string
	Done  *Usage
}

type Client interface {
	ModelInfo() ModelInfo
	Generate(ctx context.Context, req GenerateRequest) (GenerateResult, error)
	Stream(ctx context.Context, req GenerateRequest) iter.Seq2[StreamEvent, error]
}
