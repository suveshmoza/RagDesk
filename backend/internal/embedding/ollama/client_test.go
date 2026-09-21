package ollama_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding/ollama"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

func TestEmbedSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embed" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["model"] != "nomic-embed-text" {
			t.Fatalf("model = %#v", body["model"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"embeddings": [][]float32{{3, 4, 0}},
		})
	}))
	defer srv.Close()

	c, err := ollama.New(ollama.Options{
		BaseURL:    srv.URL,
		Model:      "nomic-embed-text",
		Dimensions: 3,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	vecs, err := c.Embed(context.Background(), []string{"hello"})
	if err != nil {
		t.Fatal(err)
	}
	if len(vecs) != 1 || len(vecs[0]) != 3 {
		t.Fatalf("vecs = %#v", vecs)
	}
	// L2-normalized 3,4,0 → 0.6, 0.8, 0
	if vecs[0][0] < 0.59 || vecs[0][0] > 0.61 || vecs[0][1] < 0.79 || vecs[0][1] > 0.81 {
		t.Fatalf("normalized = %#v", vecs[0])
	}
}

func TestEmbedModelMissingIsUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c, err := ollama.New(ollama.Options{BaseURL: srv.URL, Model: "missing", Dimensions: 3, HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Embed(context.Background(), []string{"x"})
	if providers.KindOf(err) != providers.KindUnavailable {
		t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
	}
}

func TestEmbedRejectsEmpty(t *testing.T) {
	c, err := ollama.New(ollama.Options{BaseURL: "http://example.invalid", Model: "m", Dimensions: 3})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Embed(context.Background(), nil)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind = %v", providers.KindOf(err))
	}
}
