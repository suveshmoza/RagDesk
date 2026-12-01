package sse

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const sseWriteTimeout = 30 * time.Second

// DefaultHeartbeat keeps proxies and browsers from closing an idle stream while retrieval or the model is slow.
const DefaultHeartbeat = 15 * time.Second

// SSEWriter writes server-sent events. Event and heartbeat writes are serialized by mu,
// so a heartbeat goroutine can run next to the handler without interleaving frames.
type SSEWriter struct {
	w       http.ResponseWriter
	flusher http.Flusher

	mu  sync.Mutex
	seq int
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
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	payload["seq"] = s.seq
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return s.write(fmt.Sprintf("event: %s\ndata: %s\n\n", name, data))
}

// Heartbeat writes an SSE comment frame. Clients ignore it and it does not advance seq.
func (s *SSEWriter) Heartbeat() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.write(": keepalive\n\n")
}

// StartHeartbeat sends a heartbeat every interval until ctx ends, a write fails, or stop is called.
// stop waits for the goroutine, so it is safe to return from the handler right after calling it.
func (s *SSEWriter) StartHeartbeat(ctx context.Context, interval time.Duration) (stop func()) {
	if interval <= 0 {
		return func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := s.Heartbeat(); err != nil {
					return
				}
			}
		}
	}()
	return func() {
		cancel()
		<-done
	}
}

// write sends one frame and flushes. The caller holds mu.
func (s *SSEWriter) write(frame string) error {
	_ = http.NewResponseController(s.w).SetWriteDeadline(time.Now().Add(sseWriteTimeout))
	if _, err := fmt.Fprint(s.w, frame); err != nil {
		return err
	}
	s.flusher.Flush()
	return nil
}
