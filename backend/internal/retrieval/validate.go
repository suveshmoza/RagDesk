// Package retrieval embeds questions, searches the vector index, and selects trusted context.
package retrieval

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

// ValidateQuestion lightly normalizes a user question and enforces length limits.
// It does not collapse internal blank lines or alter Markdown.
func ValidateQuestion(q string, maxChars int) (string, error) {
	if maxChars <= 0 {
		return "", providers.NewError(providers.KindInvalidRequest, "max question chars must be positive")
	}
	if !utf8.ValidString(q) {
		return "", providers.NewError(providers.KindInvalidRequest, "question is not valid utf-8")
	}

	q = strings.TrimPrefix(q, "\ufeff")
	q = strings.ReplaceAll(q, "\r\n", "\n")
	q = strings.ReplaceAll(q, "\r", "\n")
	q = strings.TrimSpace(q)

	if q == "" {
		return "", providers.NewError(providers.KindInvalidRequest, "question is empty")
	}

	n := utf8.RuneCountInString(q)
	if n > maxChars {
		return "", providers.NewError(
			providers.KindInvalidRequest,
			fmt.Sprintf("question exceeds %d characters", maxChars),
		)
	}
	return q, nil
}
