//go:build !solution

package exercise

import "time"

// RetryBackoff calls f up to attempts times, and stops at the first nil result. It
// waits base after the first failure, 2*base after the second, 4*base after the
// third, and so on, doubling each time. It does not wait after the last attempt.
// attempts of 0 or less means one call. It returns nil on success, or the error from
// the last call.
func RetryBackoff(attempts int, base time.Duration, f func() error) error {
	// TODO: implement
	return nil
}
