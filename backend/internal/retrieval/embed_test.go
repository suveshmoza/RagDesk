package retrieval_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding/fake"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

func TestEmbedQuestionOK(t *testing.T) {
	emb, err := fake.New(fake.Options{Dimensions: 8, MaxBatch: 4})
	if err != nil {
		t.Fatal(err)
	}
	got, err := retrieval.EmbedQuestion(context.Background(), emb, "how do refunds work?", 8, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Vector) != 8 {
		t.Fatalf("dims=%d", len(got.Vector))
	}
	if got.Dims != 8 || got.Model == "" {
		t.Fatalf("meta=%+v", got)
	}
}

func TestEmbedQuestionDimMismatchModelInfo(t *testing.T) {
	emb, err := fake.New(fake.Options{Dimensions: 8, MaxBatch: 4})
	if err != nil {
		t.Fatal(err)
	}
	_, err = retrieval.EmbedQuestion(context.Background(), emb, "hello", 16, time.Second)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
	}
}

func TestEmbedQuestionPropagatesTimeout(t *testing.T) {
	emb := &slowEmbed{dims: 4, delay: 50 * time.Millisecond}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := retrieval.EmbedQuestion(ctx, emb, "hello", 4, time.Second)
	if err == nil {
		t.Fatal("expected error")
	}
	if !providers.Retryable(err) && providers.KindOf(err) != providers.KindCanceled && providers.KindOf(err) != providers.KindCancelled {
		// fake slowEmbed maps ctx err via providers; accept canceled/timeout kinds
		if providers.KindOf(err) != providers.KindTimeout {
			t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
		}
	}
}

func TestEmbedQuestionNilClient(t *testing.T) {
	_, err := retrieval.EmbedQuestion(context.Background(), nil, "hi", 8, time.Second)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind=%v", providers.KindOf(err))
	}
}

func TestEmbedQuestionDeadline(t *testing.T) {
	emb := &slowEmbed{dims: 4, delay: 200 * time.Millisecond}
	_, err := retrieval.EmbedQuestion(context.Background(), emb, "hello", 4, 20*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout")
	}
	if providers.KindOf(err) != providers.KindTimeout && providers.KindOf(err) != providers.KindCanceled && providers.KindOf(err) != providers.KindCancelled {
		t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
	}
}

type slowEmbed struct {
	dims  int
	delay time.Duration
}

func (s *slowEmbed) ModelInfo() embedding.ModelInfo {
	return embedding.ModelInfo{Provider: "slow", Model: "slow", Dimensions: s.dims, MaxBatch: 1}
}

func (s *slowEmbed) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, providers.NewError(providers.KindInvalidRequest, "empty")
	}
	select {
	case <-ctx.Done():
		if errors.Is(ctx.Err(), context.Canceled) {
			return nil, providers.Canceled(ctx.Err())
		}
		return nil, providers.Timeout(ctx.Err())
	case <-time.After(s.delay):
		out := make([][]float32, len(texts))
		for i := range texts {
			v := make([]float32, s.dims)
			v[0] = 1
			out[i] = v
		}
		return out, nil
	}
}
