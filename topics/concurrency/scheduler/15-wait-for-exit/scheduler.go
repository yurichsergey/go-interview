//go:build !solution

package exercise

import "time"

// WaitForExit waits until runtime.NumGoroutine() is at most target. It returns
// true as soon as the count is at most target. It returns false if that has
// not happened after timeout.
func WaitForExit(target int, timeout time.Duration) bool {
	// TODO: implement
	return false
}
