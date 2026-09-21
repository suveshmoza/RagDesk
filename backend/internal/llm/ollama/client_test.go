package ollama_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/llm/ollama"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

func TestGenerateSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["stream"] != false {
			t.Fatalf("stream = %#v", body["stream"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"response":          "hello world",
			"done":              true,
			"prompt_eval_count": 2,
			"eval_count":        3,
		})
	}))
	defer srv.Close()

	c, err := ollama.New(ollama.Options{BaseURL: srv.URL, Model: "llama3.2", HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.Generate(context.Background(), llm.GenerateRequest{Prompt: "hi"})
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
		w.Header().Set("Content-Type", "application/x-ndjson")
		_, _ = w.Write([]byte(`{"response":"hel","done":false}` + "\n"))
		flusher.Flush()
		_, _ = w.Write([]byte(`{"response":"lo","done":false}` + "\n"))
		flusher.Flush()
		_, _ = w.Write([]byte(`{"response":"","done":true,"prompt_eval_count":1,"eval_count":2}` + "\n"))
		flusher.Flush()
	}))
	defer srv.Close()

	c, err := ollama.New(ollama.Options{BaseURL: srv.URL, Model: "llama3.2", HTTPClient: srv.Client()})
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
		w.Header().Set("Content-Type", "application/x-ndjson")
		_, _ = w.Write([]byte(`{"response":"a","done":false}` + "\n"))
		flusher.Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	c, err := ollama.New(ollama.Options{BaseURL: srv.URL, Model: "llama3.2", HTTPClient: srv.Client()})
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
	c, err := ollama.New(ollama.Options{BaseURL: "http://example.invalid", Model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Generate(context.Background(), llm.GenerateRequest{Prompt: "  "})
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind = %v", providers.KindOf(err))
	}
}
