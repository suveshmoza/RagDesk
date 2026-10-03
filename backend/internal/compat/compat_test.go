package compat_test

import (
	"context"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/compat"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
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

func TestCheckCompatibilityOK(t *testing.T) {
	cfg := config.Config{Provider: config.Provider{Vector: config.Vector{Name: config.VectorPGVector, Dimension: 768}}}
	err := compat.CheckCompatibility(cfg, stubEmbed{dim: 768})
	if err != nil {
		t.Fatalf("CheckCompatibility: %v", err)
	}
}

func TestCheckCompatibilityDefaultDimForPGVector(t *testing.T) {
	cfg := config.Config{Provider: config.Provider{Vector: config.Vector{Name: config.VectorPGVector, Dimension: 0}}}
	if got := compat.ExpectedEmbeddingDimension(cfg); got != 768 {
		t.Fatalf("ExpectedEmbeddingDimension = %d", got)
	}
	err := compat.CheckCompatibility(cfg, stubEmbed{dim: 768})
	if err != nil {
		t.Fatalf("CheckCompatibility: %v", err)
	}
}

func TestCheckCompatibilityDimMismatch(t *testing.T) {
	cfg := config.Config{Provider: config.Provider{Vector: config.Vector{Name: config.VectorPGVector, Dimension: 768}}}
	err := compat.CheckCompatibility(cfg, stubEmbed{dim: 384})
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
	}
}

func TestCheckCompatibilityRejectsNon768PGVector(t *testing.T) {
	cfg := config.Config{Provider: config.Provider{Vector: config.Vector{Name: config.VectorPGVector, Dimension: 1536}}}
	err := compat.CheckCompatibility(cfg, stubEmbed{dim: 1536})
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
	}
}
