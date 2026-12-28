package exercise

import (
	"sync/atomic"
	"testing"
)

func TestForEachIndex(t *testing.T) {
	for _, n := range []int{0, 1, 5, 100} {
		calls := make([]atomic.Int32, n)
		ForEachIndex(n, func(i int) {
			calls[i].Add(1)
		})

		// ForEachIndex must not return before every call has finished.
		for i := range calls {
			if got := calls[i].Load(); got != 1 {
				t.Errorf("n=%d: index %d was called %d times, want 1", n, i, got)
			}
		}
	}
}
