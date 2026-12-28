//go:build solution

package exercise

import (
	"errors"
	"time"
)

// ErrTimeout is returned by WithTimeout when f has not returned in time.
var ErrTimeout = errors.New("timed out")

// WithTimeout runs f and returns its result. If f has not returned after d, it
// returns 0 and ErrTimeout. f keeps running in the background, and its result is
// dropped, so the goroutine must not block after the timeout.
func WithTimeout(f func() int, d time.Duration) (int, error) {
	done := make(chan int, 1)
	go func() {
		done <- f()
	}()

	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case v := <-done:
		return v, nil
	case <-timer.C:
		return 0, ErrTimeout
	}
}
