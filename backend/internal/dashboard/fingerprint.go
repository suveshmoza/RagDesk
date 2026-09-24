package dashboard

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
)

var (
	spaceRE    = regexp.MustCompile(`\s+`)
	nonAlnumRE = regexp.MustCompile(`[^a-z0-9\s]+`)
)

// QuestionFingerprint returns a privacy-conscious grouping key for live knowledge-gap
// aggregates. It lowercases, strips non-alphanumeric characters, collapses whitespace,
// then SHA-256 hashes. Raw question text is never used as a public identifier.
func QuestionFingerprint(question string) string {
	s := strings.ToLower(strings.TrimSpace(question))
	s = nonAlnumRE.ReplaceAllString(s, "")
	s = spaceRE.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
