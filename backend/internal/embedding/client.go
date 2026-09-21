package embedding

import "context"

type ModelInfo struct {
	Provider       string
	Model          string
	Dimensions     int
	MaxInputTokens int // 0 = unknown/unspecified
	MaxBatch       int // max texts per Embed call
}

type Client interface {
	ModelInfo() ModelInfo
	// Embed returns one vector per input text, same order.
	// Empty input → KindInvalidRequest.
	// Context cancel/timeout propagated as provider errors.
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}
