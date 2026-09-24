package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const sseWriteTimeout = 30 * time.Second

// sseWriter emits typed SSE events with monotonically increasing sequence numbers.
type sseWriter struct {
	w       http.ResponseWriter
	flusher http.Flusher
	seq     int
}

func newSSEWriter(w http.ResponseWriter) (*sseWriter, error) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return nil, fmt.Errorf("streaming unsupported")
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()
	return &sseWriter{w: w, flusher: flusher}, nil
}

func (s *sseWriter) nextSeq() int {
	s.seq++
	return s.seq
}

func (s *sseWriter) Event(name string, payload map[string]any) error {
	if payload == nil {
		payload = map[string]any{}
	}
	payload["seq"] = s.nextSeq()
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if rc := http.NewResponseController(s.w); rc != nil {
		_ = rc.SetWriteDeadline(time.Now().Add(sseWriteTimeout))
	}
	if _, err := fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", name, data); err != nil {
		return err
	}
	s.flusher.Flush()
	return nil
}
