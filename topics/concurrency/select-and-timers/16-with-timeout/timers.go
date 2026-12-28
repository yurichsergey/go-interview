//go:build !solution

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
	// TODO: implement
	return 0, nil
}
