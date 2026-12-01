package ingestion

import (
	"strconv"

	"github.com/google/uuid"
)

// chunkNamespace is a fixed UUID namespace for deterministic chunk IDs (RagDesk chunks).
var chunkNamespace = uuid.MustParse("6f1c2a90-4b7e-4d11-9c3a-1e5b8f0d2a77")

// DeterministicChunkID derives a stable chunk primary key from content identity.
// Re-indexing the same document with the same chunker/content yields the same IDs,
// so eval expected_chunk_ids and provenance stay valid across re-index.
func DeterministicChunkID(orgID, documentID uuid.UUID, chunkerVersion, contentHash string, index int) uuid.UUID {
	name := make([]byte, 0, 128)
	name = append(name, orgID[:]...)
	name = append(name, documentID[:]...)
	name = append(name, []byte(chunkerVersion)...)
	name = append(name, 0)
	name = append(name, []byte(contentHash)...)
	name = append(name, 0)
	name = append(name, []byte(strconv.Itoa(index))...)
	return uuid.NewSHA1(chunkNamespace, name)
}
