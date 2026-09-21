package memory_test

import (
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/store/vector/memory"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector/vectortest"
)

func TestMemoryStoreContract(t *testing.T) {
	const dim = 16
	s, err := memory.New(dim)
	if err != nil {
		t.Fatal(err)
	}
	vectortest.Contract(t, s, dim)
}
