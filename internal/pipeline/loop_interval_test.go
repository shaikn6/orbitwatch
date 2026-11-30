package pipeline

import (
	"context"
	"testing"
	"time"
)

// `orbitwatch watch -every 0s` reaches Loop with interval 0, and
// time.NewTicker panics for a non-positive interval. Loop must return an
// error instead, without running a cycle.
func TestLoopRejectsNonPositiveInterval(t *testing.T) {
	for _, interval := range []time.Duration{0, -time.Second} {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		ran := false
		err := Loop(ctx, interval, func(context.Context) error { ran = true; return nil }, func(error) {})
		cancel()
		if err == nil {
			t.Errorf("interval %v: expected an error, got nil", interval)
		}
		if ran {
			t.Errorf("interval %v: cycle ran despite invalid interval", interval)
		}
	}
}
