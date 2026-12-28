//go:build !solution

package exercise

import "time"

// Limiter is a token-bucket rate limiter. Its bucket holds up to burst tokens,
// and tokens are added at ratePerSecond. Each allowed call uses one token. It
// is safe for concurrent use.
type Limiter struct{}

// NewLimiter returns a limiter with a full bucket. It counts time from start.
func NewLimiter(ratePerSecond float64, burst int, start time.Time) *Limiter {
	// TODO: implement
	return &Limiter{}
}

// Allow adds the tokens earned since the last call, up to the burst size. If a
// token is available, it uses one and returns true. Otherwise it returns false.
// A now that is earlier than the last call adds no tokens.
func (l *Limiter) Allow(now time.Time) bool {
	// TODO: implement
	return false
}
