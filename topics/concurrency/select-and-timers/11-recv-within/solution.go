//go:build solution

package exercise

import "time"

// RecvWithin waits up to d for a value on ch. It returns the value and true when a
// value arrives in time. It returns 0 and false when the wait times out. If ch is
// closed, it returns 0 and false straight away.
func RecvWithin(ch <-chan int, d time.Duration) (int, bool) {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case v, ok := <-ch:
		return v, ok
	case <-timer.C:
		return 0, false
	}
}
