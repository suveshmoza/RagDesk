package llmtest

import (
	"context"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

// Contract exercises shared llm.Client behavior (non-scripted).
func Contract(t *testing.T, c llm.Client) {
	t.Helper()
	info := c.ModelInfo()
	if info.Provider == "" || info.Model == "" {
		t.Fatalf("ModelInfo incomplete: %#v", info)
	}

	t.Run("empty_prompt_generate", func(t *testing.T) {
		_, err := c.Generate(context.Background(), llm.GenerateRequest{Prompt: "  "})
		if providers.KindOf(err) != providers.KindInvalidRequest {
			t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
		}
	})

	t.Run("empty_prompt_stream", func(t *testing.T) {
		var got error
		for _, err := range c.Stream(context.Background(), llm.GenerateRequest{Prompt: ""}) {
			got = err
			break
		}
		if providers.KindOf(got) != providers.KindInvalidRequest {
			t.Fatalf("kind = %v err=%v", providers.KindOf(got), got)
		}
	})

	t.Run("generate_ok", func(t *testing.T) {
		res, err := c.Generate(context.Background(), llm.GenerateRequest{Prompt: "hello"})
		if err != nil {
			t.Fatal(err)
		}
		if res.Text == "" {
			t.Fatal("empty text")
		}
	})

	t.Run("stream_completes", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var sawDone bool
		for ev, err := range c.Stream(ctx, llm.GenerateRequest{Prompt: "hello"}) {
			if err != nil {
				t.Fatalf("stream err: %v", err)
			}
			if ev.Done != nil {
				sawDone = true
			}
		}
		if !sawDone {
			t.Fatal("expected Done event")
		}
	})
}
