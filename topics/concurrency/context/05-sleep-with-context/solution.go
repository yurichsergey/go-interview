//go:build solution

package exercise

import (
	"context"
	"time"
)

// Sleep waits for duration d, or until ctx is done, whichever comes first. It
// returns nil if the full duration passed, and ctx.Err() if the context was
// done first.
func Sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
