//go:build solution

package exercise

import "time"

// RecvWithTimeout waits up to d for a value from ch. It returns the value and
// true if one arrives in time. It returns 0 and false if the timeout expires
// or if ch is closed.
func RecvWithTimeout(ch <-chan int, d time.Duration) (int, bool) {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case v, ok := <-ch:
		return v, ok
	case <-timer.C:
		return 0, false
	}
}
