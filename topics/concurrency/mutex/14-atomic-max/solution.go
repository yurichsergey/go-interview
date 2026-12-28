//go:build solution

package exercise

import "sync/atomic"

// AtomicMax sets *v to x if x is greater than the current value. Otherwise it
// leaves *v alone. Many goroutines may call it at once, and the final value is
// the largest value that was passed in. It does not use a mutex.
func AtomicMax(v *atomic.Int64, x int64) {
	for {
		cur := v.Load()
		if x <= cur {
			return
		}
		if v.CompareAndSwap(cur, x) {
			return
		}
	}
}
