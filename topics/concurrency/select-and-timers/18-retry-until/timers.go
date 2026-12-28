//go:build !solution

package exercise

import "time"

// RetryUntil calls attempt right away, and then about once every millisecond, until
// attempt returns true or the duration d has passed. It reports whether attempt
// returned true.
func RetryUntil(d time.Duration, attempt func() bool) bool {
	// TODO: implement
	return false
}
