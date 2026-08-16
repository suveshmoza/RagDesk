package jobs

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"strings"
	"time"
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

func backoffWithJitter(attempt int, base, capDelay time.Duration) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	delay := base
	for i := 1; i < attempt; i++ {
		if delay > capDelay/2 {
			delay = capDelay
			break
		}
		delay *= 2
	}
	if delay > capDelay {
		delay = capDelay
	}
	// ±20% jitter
	j := delay / 5
	if j <= 0 {
		return delay
	}
	n := randUint64() % (uint64(j)*2 + 1)
	out := delay - j + time.Duration(n)
	if out < 0 {
		return 0
	}
	return out
}

func randUint64() uint64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return uint64(time.Now().UnixNano())
	}
	return binary.LittleEndian.Uint64(b[:])
}

var errNilJob = errors.New("job is nil")
