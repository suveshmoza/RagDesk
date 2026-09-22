// Package ingestion normalizes document text and splits it into versioned chunks.
//
// Token counting is a deterministic approximation: split on Unicode whitespace and
// on runs of punctuation, then count non-empty pieces. It is not tiktoken-compatible;
// changing the estimator requires bumping ChunkConfig.Version.
package ingestion

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrEmptyContent is returned when normalized input has no usable text.
var ErrEmptyContent = errors.New("empty content")

// CanonicalForHash prepares upload bytes for content_hash and storage:
// valid UTF-8, strip BOM, normalize newlines, then full Normalize rules.
func CanonicalForHash(raw []byte) (string, error) {
	if !utf8.Valid(raw) {
		return "", fmt.Errorf("invalid utf-8")
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	return Normalize(string(raw))
}

// Normalize produces canonical Markdown/plain text for hashing and chunking.
func Normalize(raw string) (string, error) {
	if !utf8.ValidString(raw) {
		return "", fmt.Errorf("invalid utf-8")
	}
	raw = strings.TrimPrefix(raw, "\ufeff")
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")

	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRightFunc(line, func(r rune) bool {
			return r == ' ' || r == '\t'
		})
	}

	var out []string
	blankRun := 0
	for _, line := range lines {
		if line == "" {
			blankRun++
			if blankRun <= 2 {
				out = append(out, "")
			}
			continue
		}
		blankRun = 0
		out = append(out, line)
	}

	// Trim leading/trailing blank lines.
	start, end := 0, len(out)
	for start < end && out[start] == "" {
		start++
	}
	for end > start && out[end-1] == "" {
		end--
	}
	canonical := strings.Join(out[start:end], "\n")
	if strings.TrimSpace(canonical) == "" {
		return "", ErrEmptyContent
	}
	return canonical, nil
}

// ContentHash returns hex-encoded SHA-256 of canonical content.
func ContentHash(canonical string) string {
	sum := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(sum[:])
}

// ChunkContentHash hashes chunk payload fields that affect retrieval identity.
func ChunkContentHash(content, headingPath, chunkerVersion string) string {
	sum := sha256.Sum256([]byte(chunkerVersion + "\x00" + headingPath + "\x00" + content))
	return hex.EncodeToString(sum[:])
}

// CountTokens approximates token count by splitting on whitespace and punctuation.
func CountTokens(s string) int {
	if s == "" {
		return 0
	}
	n := 0
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			n++
			b.Reset()
		}
	}
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			flush()
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			flush()
			n++ // count punctuation as its own token
		default:
			b.WriteRune(r)
		}
	}
	flush()
	return n
}
