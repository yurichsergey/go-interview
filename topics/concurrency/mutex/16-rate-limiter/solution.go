//go:build solution

package exercise

import (
	"sync"
	"time"
)

// Limiter is a token-bucket rate limiter. Its bucket holds up to burst tokens,
// and tokens are added at ratePerSecond. Each allowed call uses one token. It
// is safe for concurrent use.
type Limiter struct {
	mu     sync.Mutex
	rate   float64 // tokens added per second
	burst  float64 // most tokens the bucket holds
	tokens float64
	last   time.Time
}

// NewLimiter returns a limiter with a full bucket. It counts time from start.
func NewLimiter(ratePerSecond float64, burst int, start time.Time) *Limiter {
	return &Limiter{
		rate:   ratePerSecond,
		burst:  float64(burst),
		tokens: float64(burst),
		last:   start,
	}
}

// Allow adds the tokens earned since the last call, up to the burst size. If a
// token is available, it uses one and returns true. Otherwise it returns false.
// A now that is earlier than the last call adds no tokens.
func (l *Limiter) Allow(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.After(l.last) {
		l.tokens = min(l.burst, l.tokens+now.Sub(l.last).Seconds()*l.rate)
		l.last = now
	}
	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}
