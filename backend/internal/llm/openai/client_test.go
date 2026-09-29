package openai_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/llm/openai"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

func TestGenerateSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer lm-studio" {
			t.Fatalf("authorization = %q", r.Header.Get("Authorization"))
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["stream"] != false {
			t.Fatalf("stream = %#v", body["stream"])
		}
		if body["max_tokens"] != float64(32) {
			t.Fatalf("max_tokens = %#v", body["max_tokens"])
		}
		msgs, _ := body["messages"].([]any)
		if len(msgs) != 2 {
			t.Fatalf("messages = %#v", body["messages"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": "hello world"}},
			},
			"usage": map[string]any{"prompt_tokens": 2, "completion_tokens": 3},
		})
	}))
	defer srv.Close()

	c, err := openai.New(openai.Options{BaseURL: srv.URL + "/v1", APIKey: "lm-studio", Model: "chat", HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.Generate(context.Background(), llm.GenerateRequest{System: "Be brief.", Prompt: "hi", MaxTokens: 32})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != "hello world" || res.Usage.PromptTokens != 2 || res.Usage.CompletionTokens != 3 {
		t.Fatalf("res = %#v", res)
	}
}

func TestStreamTokensThenDone(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("no flusher")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"hel\"}}]}\n\n"))
		flusher.Flush()
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}],\"usage\":{\"prompt_tokens\":1,\"completion_tokens\":2}}\n\n"))
		flusher.Flush()
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
		flusher.Flush()
	}))
	defer srv.Close()

	c, err := openai.New(openai.Options{BaseURL: srv.URL + "/v1", APIKey: "k", Model: "chat", HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	ch, err := c.Stream(context.Background(), llm.GenerateRequest{Prompt: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	var tokens []string
	var done bool
	for ev := range ch {
		if ev.Err != nil {
			t.Fatalf("event err: %v", ev.Err)
		}
		if ev.Token != nil {
			tokens = append(tokens, *ev.Token)
		}
		if ev.Done != nil {
			done = true
			if ev.Done.CompletionTokens != 2 {
				t.Fatalf("usage = %#v", ev.Done)
			}
		}
	}
	if strings.Join(tokens, "") != "hello" || !done {
		t.Fatalf("tokens=%v done=%v", tokens, done)
	}
}

func TestStreamHonorsCancel(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		flusher, _ := w.(http.Flusher)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"a\"}}]}\n\n"))
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	c, err := openai.New(openai.Options{BaseURL: srv.URL + "/v1", APIKey: "k", Model: "chat", HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	ch, err := c.Stream(ctx, llm.GenerateRequest{Prompt: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	<-started
	cancel()

	deadline := time.After(2 * time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("stream did not close after cancel")
		}
	}
}

func TestGenerateEmptyPrompt(t *testing.T) {
	c, err := openai.New(openai.Options{BaseURL: "http://example.invalid/v1", APIKey: "k", Model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Generate(context.Background(), llm.GenerateRequest{Prompt: "  "})
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind = %v", providers.KindOf(err))
	}
}
