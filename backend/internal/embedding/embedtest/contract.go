package embedtest

import (
	"context"
	"reflect"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

// Contract exercises shared embedding.Client behavior.
func Contract(t *testing.T, c embedding.Client) {
	t.Helper()
	info := c.ModelInfo()
	if info.Dimensions <= 0 {
		t.Fatal("ModelInfo.Dimensions must be > 0")
	}
	if info.Provider == "" || info.Model == "" {
		t.Fatalf("ModelInfo incomplete: %#v", info)
	}

	t.Run("empty_batch", func(t *testing.T) {
		_, err := c.Embed(context.Background(), nil)
		if providers.KindOf(err) != providers.KindInvalidRequest {
			t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
		}
	})

	t.Run("empty_string", func(t *testing.T) {
		_, err := c.Embed(context.Background(), []string{""})
		if providers.KindOf(err) != providers.KindInvalidRequest {
			t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
		}
	})

	t.Run("one_vector_per_text", func(t *testing.T) {
		vecs, err := c.Embed(context.Background(), []string{"alpha", "beta"})
		if err != nil {
			t.Fatal(err)
		}
		if len(vecs) != 2 {
			t.Fatalf("len = %d", len(vecs))
		}
		for i, v := range vecs {
			if len(v) != info.Dimensions {
				t.Fatalf("vec[%d] dim = %d", i, len(v))
			}
		}
	})

	t.Run("deterministic", func(t *testing.T) {
		a, err := c.Embed(context.Background(), []string{"same"})
		if err != nil {
			t.Fatal(err)
		}
		b, err := c.Embed(context.Background(), []string{"same"})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(a, b) {
			t.Fatal("expected identical embeddings for same input")
		}
	})

	t.Run("different_texts_differ", func(t *testing.T) {
		a, err := c.Embed(context.Background(), []string{"one"})
		if err != nil {
			t.Fatal(err)
		}
		b, err := c.Embed(context.Background(), []string{"two"})
		if err != nil {
			t.Fatal(err)
		}
		if reflect.DeepEqual(a[0], b[0]) {
			t.Fatal("expected different embeddings")
		}
	})
}
