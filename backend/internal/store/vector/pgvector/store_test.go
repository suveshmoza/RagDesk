package pgvector_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector/pgvector"
)

func TestNewRequiresOptions(t *testing.T) {
	_, err := pgvector.New(nil, pgvector.Options{Dimensions: 768, EmbeddingModel: "m"})
	if providers.KindOf(err) != providers.KindInvalidRequest {
		t.Fatalf("kind = %v", providers.KindOf(err))
	}
}

func TestValidateRecordHelpersViaUpsertShape(t *testing.T) {
	// Compile-time check that Record shape matches adapter expectations.
	id := uuid.New()
	_ = vector.Record{
		ID:     id,
		Vector: make([]float32, 768),
		Metadata: vector.Metadata{
			ChunkID: id,
			OrgID:   uuid.New(),
		},
	}
}
