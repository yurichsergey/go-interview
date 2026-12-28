//go:build solution

package exercise

import (
	"runtime"
	"time"
)

// WaitForExit waits until runtime.NumGoroutine() is at most target. It returns
// true as soon as the count is at most target. It returns false if that has
// not happened after timeout.
func WaitForExit(target int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for runtime.NumGoroutine() > target {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
	return true
}
