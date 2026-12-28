//go:build solution

package exercise

import "time"

// Clock tells the current time. Production code uses RealClock. Tests pass
// a fake Clock so the result does not depend on when the test runs.
type Clock interface {
	Now() time.Time
}

// RealClock is a Clock that uses the system time.
type RealClock struct{}

// Now returns the current time.
func (RealClock) Now() time.Time {
	return time.Now()
}

// Greeting returns a greeting for the hour of c.Now():
//
//   - before 12:00 -> "good morning"
//   - before 18:00 -> "good afternoon"
//   - otherwise    -> "good evening"
func Greeting(c Clock) string {
	hour := c.Now().Hour()
	switch {
	case hour < 12:
		return "good morning"
	case hour < 18:
		return "good afternoon"
	default:
		return "good evening"
	}
}
