package ingestion

import (
	"fmt"

	"github.com/google/uuid"
)

// VectorID returns the deterministic external id for a chunk embedding.
// Format: "orgID/documentID/documentVersion/chunkIndex"
func VectorID(orgID, documentID uuid.UUID, documentVersion, chunkIndex int) string {
	return fmt.Sprintf("%s/%s/%d/%d", orgID.String(), documentID.String(), documentVersion, chunkIndex)
}
