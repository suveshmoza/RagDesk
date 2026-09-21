package llm

import "context"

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

type StreamEvent struct {
	Token *string
	Done  *Usage
	Err   error
}

type Client interface {
	ModelInfo() ModelInfo
	Generate(ctx context.Context, req GenerateRequest) (GenerateResult, error)
	Stream(ctx context.Context, req GenerateRequest) (<-chan StreamEvent, error)
}
