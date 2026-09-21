package fake_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/llm/fake"
	"github.com/suveshmoza/ragdesk/backend/internal/llm/llmtest"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

func TestFakeLLMContract(t *testing.T) {
	llmtest.Contract(t, fake.New(fake.Options{}))
}

func TestFakeLLMScripts(t *testing.T) {
	c := fake.New(fake.Options{})

	t.Run("refuse", func(t *testing.T) {
		res, err := c.Generate(context.Background(), llm.GenerateRequest{Prompt: "SCRIPT:refuse please"})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.ToLower(res.Text), "cannot") {
			t.Fatalf("text = %q", res.Text)
		}
	})

	t.Run("malformed_citation", func(t *testing.T) {
		res, err := c.Generate(context.Background(), llm.GenerateRequest{Prompt: "SCRIPT:malformed_citation"})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(res.Text, "[chunk_not_a_uuid]") {
			t.Fatalf("text = %q", res.Text)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		_, err := c.Generate(ctx, llm.GenerateRequest{Prompt: "SCRIPT:timeout"})
		if providers.KindOf(err) != providers.KindTimeout {
			t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
		}
	})

	t.Run("stream_ok", func(t *testing.T) {
		ch, err := c.Stream(context.Background(), llm.GenerateRequest{Prompt: "SCRIPT:stream_ok"})
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		var done bool
		for ev := range ch {
			if ev.Err != nil {
				t.Fatal(ev.Err)
			}
			if ev.Token != nil {
				b.WriteString(*ev.Token)
			}
			if ev.Done != nil {
				done = true
			}
		}
		if b.String() != "hello world" || !done {
			t.Fatalf("got %q done=%v", b.String(), done)
		}
	})

	t.Run("stream_fail", func(t *testing.T) {
		ch, err := c.Stream(context.Background(), llm.GenerateRequest{Prompt: "SCRIPT:stream_fail"})
		if err != nil {
			t.Fatal(err)
		}
		var sawErr bool
		var tokens int
		for ev := range ch {
			if ev.Token != nil {
				tokens++
			}
			if ev.Err != nil {
				sawErr = true
				if providers.KindOf(ev.Err) != providers.KindUnavailable {
					t.Fatalf("kind = %v", providers.KindOf(ev.Err))
				}
			}
		}
		if tokens < 2 || !sawErr {
			t.Fatalf("tokens=%d sawErr=%v", tokens, sawErr)
		}
	})
}
