//go:build solution

package exercise

import "time"

// ResetTimer makes t fire after d, even when t has already fired and its value has
// not been read. A stale value must not make the new wait end early, so ResetTimer
// removes any value that is still waiting on t.C before it resets the timer.
func ResetTimer(t *time.Timer, d time.Duration) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
	t.Reset(d)
}
