package exercise

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestRunWithLimit(t *testing.T) {
	for _, limit := range []int{1, 2, 3} {
		var running, peak, finished atomic.Int32

		task := func() {
			n := running.Add(1)
			// Record the highest number of tasks running at once.
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			// Sleep briefly so that tasks overlap if the limit allows it.
			time.Sleep(5 * time.Millisecond)
			running.Add(-1)
			finished.Add(1)
		}

		tasks := make([]func(), 10)
		for i := range tasks {
			tasks[i] = task
		}
		RunWithLimit(tasks, limit)

		if got := finished.Load(); got != 10 {
			t.Errorf("limit %d: %d tasks finished, want 10", limit, got)
		}
		if got := peak.Load(); got > int32(limit) {
			t.Errorf("limit %d: up to %d tasks ran at once, want at most %d", limit, got, limit)
		}
	}
}
