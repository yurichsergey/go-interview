//go:build solution

package exercise

import "time"

// RetryBackoff calls f up to attempts times, and stops at the first nil result. It
// waits base after the first failure, 2*base after the second, 4*base after the
// third, and so on, doubling each time. It does not wait after the last attempt.
// attempts of 0 or less means one call. It returns nil on success, or the error from
// the last call.
func RetryBackoff(attempts int, base time.Duration, f func() error) error {
	if attempts < 1 {
		attempts = 1
	}
	wait := base
	var err error
	for i := range attempts {
		if err = f(); err == nil {
			return nil
		}
		if i < attempts-1 {
			time.Sleep(wait)
			wait *= 2
		}
	}
	return err
}
