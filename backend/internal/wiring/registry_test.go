package wiring_test

import (
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/wiring"
)

func TestDefaultRegistryRejectsUnknown(t *testing.T) {
	r := wiring.DefaultRegistry()
	cfg := config.Config{}
	cfg.Provider.Embedding.Name = "nope"
	cfg.Provider.Vector.Dimension = 768
	if _, err := r.Embedding(cfg); err == nil {
		t.Fatal("expected unknown embedding error")
	}
	cfg.Provider.LLM.Name = "nope"
	if _, err := r.LLM(cfg); err == nil {
		t.Fatal("expected unknown llm error")
	}
	cfg.Provider.Vector.Name = "nope"
	if _, err := r.Vector(cfg, nil); err == nil {
		t.Fatal("expected unknown vector error")
	}
}
