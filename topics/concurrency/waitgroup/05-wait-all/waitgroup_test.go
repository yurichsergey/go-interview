package exercise

import (
	"sync/atomic"
	"testing"
)

func TestWaitAll(t *testing.T) {
	t.Run("no functions", func(t *testing.T) {
		WaitAll() // must return without blocking
	})

	t.Run("every function finishes before return", func(t *testing.T) {
		var done atomic.Int32
		work := func() {
			done.Add(1)
		}
		WaitAll(work, work, work)
		if got := done.Load(); got != 3 {
			t.Errorf("after WaitAll, %d functions had finished, want 3", got)
		}
	})
}
