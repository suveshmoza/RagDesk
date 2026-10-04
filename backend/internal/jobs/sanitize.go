package jobs

import (
	"strings"
)

const maxLastErrorLen = 200

func sanitizeError(err error) string {
	if err == nil {
		return "job failed"
	}
	msg := err.Error()
	lower := strings.ToLower(msg)
	for _, needle := range []string{
		"postgres://",
		"postgresql://",
		"sk-",
		"password",
		"api_key",
		"secret",
		"bearer ",
	} {
		if strings.Contains(lower, needle) {
			return "job failed"
		}
	}
	if len(msg) > maxLastErrorLen {
		return msg[:maxLastErrorLen]
	}
	return msg
}
