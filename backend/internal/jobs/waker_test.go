package jobs

import (
	"context"
	"testing"
	"time"
)

type chanWaker struct{ ch chan struct{} }

func (w chanWaker) Wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-w.ch:
		return nil
	}
}

func TestRunnerWaitUsesWaker(t *testing.T) {
	w := chanWaker{ch: make(chan struct{}, 1)}
	r := &Runner{waker: w, idlePoll: 50 * time.Millisecond}
	go func() {
		time.Sleep(5 * time.Millisecond)
		w.ch <- struct{}{}
	}()
	start := time.Now()
	if !r.wait(context.Background()) {
		t.Fatal("expected wait to return true")
	}
	if time.Since(start) > 40*time.Millisecond {
		t.Fatalf("waker did not wake promptly: %s", time.Since(start))
	}
}
