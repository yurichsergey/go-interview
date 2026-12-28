//go:build !solution

package exercise

import "time"

// RecvWithTimeout waits up to d for a value from ch. It returns the value and
// true if one arrives in time. It returns 0 and false if the timeout expires
// or if ch is closed.
func RecvWithTimeout(ch <-chan int, d time.Duration) (int, bool) {
	// TODO: implement
	return 0, false
}
