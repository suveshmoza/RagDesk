package sse

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const sseWriteTimeout = 30 * time.Second

type SSEWriter struct {
	w       http.ResponseWriter
	flusher http.Flusher
	seq     int
}

func NewSSEWriter(w http.ResponseWriter) (*SSEWriter, error) {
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
	return &SSEWriter{w: w, flusher: flusher}, nil
}

func (s *SSEWriter) Event(name string, payload map[string]any) error {
	if payload == nil {
		payload = map[string]any{}
	}
	s.seq++
	payload["seq"] = s.seq
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_ = http.NewResponseController(s.w).SetWriteDeadline(time.Now().Add(sseWriteTimeout))
	if _, err := fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", name, data); err != nil {
		return err
	}
	s.flusher.Flush()
	return nil
}
