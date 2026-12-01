package ingestion

import "github.com/suveshmoza/ragdesk/backend/internal/content"

// ErrEmptyContent is returned when normalized input has no usable text.
var ErrEmptyContent = content.ErrEmptyContent

// CanonicalForHash prepares upload bytes for content_hash and storage.
func CanonicalForHash(raw []byte) (string, error) {
	return content.CanonicalForHash(raw)
}

// Normalize produces canonical Markdown/plain text for hashing and chunking.
func Normalize(raw string) (string, error) {
	return content.Normalize(raw)
}

// ContentHash returns hex-encoded SHA-256 of canonical content.
func ContentHash(canonical string) string {
	return content.Hash(canonical)
}

// ChunkContentHash hashes chunk payload fields that affect retrieval identity.
func ChunkContentHash(payload, headingPath, chunkerVersion string) string {
	return content.ChunkHash(payload, headingPath, chunkerVersion)
}

// CountTokens approximates token count by splitting on whitespace and punctuation.
func CountTokens(s string) int {
	return content.CountTokens(s)
}
