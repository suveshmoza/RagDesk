package fake

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

// Client is a deterministic embedding.Client backed by SHA-256 of each text.
type Client struct {
	info embedding.ModelInfo
}

type Options struct {
	Provider   string
	Model      string
	Dimensions int
	MaxBatch   int
}

func New(opts Options) (*Client, error) {
	if opts.Dimensions <= 0 {
		return nil, providers.NewError(providers.KindInvalidRequest, "dimensions must be > 0")
	}
	if opts.Provider == "" {
		opts.Provider = "fake"
	}
	if opts.Model == "" {
		opts.Model = "fake-hash"
	}
	if opts.MaxBatch <= 0 {
		opts.MaxBatch = 64
	}
	return &Client{info: embedding.ModelInfo{
		Provider:   opts.Provider,
		Model:      opts.Model,
		Dimensions: opts.Dimensions,
		MaxBatch:   opts.MaxBatch,
	}}, nil
}

func (c *Client) ModelInfo() embedding.ModelInfo { return c.info }

func (c *Client) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if err := ctx.Err(); err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, providers.Canceled(err)
		}
		return nil, providers.Timeout(err)
	}
	if len(texts) == 0 {
		return nil, providers.NewError(providers.KindInvalidRequest, "texts must not be empty")
	}
	if len(texts) > c.info.MaxBatch {
		return nil, providers.NewError(providers.KindInvalidRequest, "batch exceeds max batch size")
	}
	out := make([][]float32, len(texts))
	for i, text := range texts {
		if text == "" {
			return nil, providers.NewError(providers.KindInvalidRequest, "empty text is not allowed")
		}
		out[i] = hashEmbed(text, c.info.Dimensions)
	}
	return out, nil
}

func hashEmbed(text string, dim int) []float32 {
	sum := sha256.Sum256([]byte(text))
	v := make([]float32, dim)
	seed := sum
	for i := 0; i < dim; i++ {
		if i > 0 && i%8 == 0 {
			seed = sha256.Sum256(seed[:])
		}
		off := (i % 8) * 4
		bits := binary.BigEndian.Uint32(seed[off : off+4])
		// Map to (-1, 1)
		v[i] = float32(int32(bits)) / float32(1<<31)
	}
	return l2normalize(v)
}

func l2normalize(v []float32) []float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		v[0] = 1
		return v
	}
	inv := float32(1 / math.Sqrt(sum))
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = x * inv
	}
	return out
}
