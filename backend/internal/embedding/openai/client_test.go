package openai_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding/openai"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

func TestEmbedSuccessOrdersByIndex(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/embeddings" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer lm-studio" {
			t.Fatalf("authorization = %q", r.Header.Get("Authorization"))
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["model"] != "text-embedding-nomic-embed-text-v1.5" {
			t.Fatalf("model = %#v", body["model"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"index": 1, "embedding": []float32{0, 0, 5}},
				{"index": 0, "embedding": []float32{3, 4, 0}},
			},
		})
	}))
	defer srv.Close()

	c, err := openai.New(openai.Options{
		BaseURL:    srv.URL + "/v1",
		APIKey:     "lm-studio",
		Model:      "text-embedding-nomic-embed-text-v1.5",
		Dimensions: 3,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	vecs, err := c.Embed(context.Background(), []string{"hello", "world"})
	if err != nil {
		t.Fatal(err)
	}
	if len(vecs) != 2 || len(vecs[0]) != 3 {
		t.Fatalf("vecs = %#v", vecs)
	}
	if vecs[0][0] < 0.59 || vecs[0][0] > 0.61 || vecs[0][1] < 0.79 || vecs[0][1] > 0.81 {
		t.Fatalf("normalized = %#v", vecs[0])
	}
	if vecs[1][2] < 0.99 {
		t.Fatalf("second = %#v", vecs[1])
	}
}

func TestEmbedModelMissingIsUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c, err := openai.New(openai.Options{BaseURL: srv.URL, APIKey: "k", Model: "missing", Dimensions: 3, HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Embed(context.Background(), []string{"x"})
	if providers.KindOf(err) != providers.KindUnavailable {
		t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
	}
}

func TestEmbedRejectsEmpty(t *testing.T) {
	c, err := openai.New(openai.Options{BaseURL: "http://example.invalid/v1", APIKey: "k", Model: "m", Dimensions: 3})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Embed(context.Background(), nil)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind = %v", providers.KindOf(err))
	}
}
