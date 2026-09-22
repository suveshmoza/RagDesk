package compat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/compat"
	"github.com/suveshmoza/ragdesk/backend/internal/config"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
)

type stubEmbed struct {
	dim int
	err error
}

func (s stubEmbed) ModelInfo() embedding.ModelInfo {
	return embedding.ModelInfo{Provider: "stub", Model: "stub", Dimensions: s.dim, MaxBatch: 8}
}

func (s stubEmbed) Embed(context.Context, []string) ([][]float32, error) {
	if s.err != nil {
		return nil, s.err
	}
	v := make([]float32, s.dim)
	v[0] = 1
	return [][]float32{v}, nil
}

type stubVector struct {
	health error
}

func (s stubVector) Provider() string { return "stub" }
func (s stubVector) Upsert(context.Context, []vector.Record) error {
	return nil
}
func (s stubVector) Query(context.Context, vector.QueryRequest) ([]vector.QueryHit, error) {
	return nil, nil
}
func (s stubVector) Delete(context.Context, uuid.UUID, []uuid.UUID) error { return nil }
func (s stubVector) Health(context.Context) error                         { return s.health }

func TestCheckCompatibilityOK(t *testing.T) {
	cfg := config.Config{VectorProvider: config.VectorPGVector, EmbeddingDimension: 768}
	err := compat.CheckCompatibility(context.Background(), cfg, stubEmbed{dim: 768}, stubVector{})
	if err != nil {
		t.Fatalf("CheckCompatibility: %v", err)
	}
}

func TestCheckCompatibilityDefaultDimForPGVector(t *testing.T) {
	cfg := config.Config{VectorProvider: config.VectorPGVector, EmbeddingDimension: 0}
	if got := compat.ExpectedEmbeddingDimension(cfg); got != 768 {
		t.Fatalf("ExpectedEmbeddingDimension = %d", got)
	}
	err := compat.CheckCompatibility(context.Background(), cfg, stubEmbed{dim: 768}, nil)
	if err != nil {
		t.Fatalf("CheckCompatibility: %v", err)
	}
}

func TestCheckCompatibilityDimMismatch(t *testing.T) {
	cfg := config.Config{VectorProvider: config.VectorPGVector, EmbeddingDimension: 768}
	err := compat.CheckCompatibility(context.Background(), cfg, stubEmbed{dim: 384}, nil)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
	}
}

func TestCheckCompatibilityRejectsNon768PGVector(t *testing.T) {
	cfg := config.Config{VectorProvider: config.VectorPGVector, EmbeddingDimension: 1536}
	err := compat.CheckCompatibility(context.Background(), cfg, stubEmbed{dim: 1536}, nil)
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
	}
}

func TestCheckCompatibilityReadyRequireProviders(t *testing.T) {
	cfg := config.Config{
		VectorProvider:        config.VectorPGVector,
		EmbeddingDimension:    768,
		ReadyRequireProviders: true,
	}
	healthErr := providers.NewError(providers.KindUnavailable, "down")
	err := compat.CheckCompatibility(context.Background(), cfg, stubEmbed{dim: 768}, stubVector{health: healthErr})
	if providers.KindOf(err) != providers.KindUnavailable {
		t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
	}
}
