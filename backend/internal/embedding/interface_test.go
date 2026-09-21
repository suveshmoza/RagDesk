package embedding_test

import (
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding/fake"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	llmfake "github.com/suveshmoza/ragdesk/backend/internal/llm/fake"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector/memory"
)

func TestInterfacesCompile(t *testing.T) {
	var _ embedding.Client
	var _ llm.Client
	var _ vector.Store

	emb, err := fake.New(fake.Options{Dimensions: 8})
	if err != nil {
		t.Fatal(err)
	}
	var _ embedding.Client = emb

	var _ llm.Client = llmfake.New(llmfake.Options{})

	mem, err := memory.New(8)
	if err != nil {
		t.Fatal(err)
	}
	var _ vector.Store = mem
}
