//go:build solution

package exercise

import (
	"context"
	"time"
)

// WithTimeoutResult runs f and returns its result. If f does not finish within
// d, or if ctx is done first, it returns 0 and the context's error. f runs in
// its own goroutine, so it keeps running after a timeout. Its result is then
// discarded. Go cannot stop a goroutine, so f must watch its own context if it
// can.
func WithTimeoutResult(ctx context.Context, d time.Duration, f func() int) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel()

	// The buffer lets f send its result and exit, even after we have stopped
	// waiting for it.
	result := make(chan int, 1)
	go func() {
		result <- f()
	}()

	select {
	case v := <-result:
		return v, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}
