//go:build solution

package exercise

import (
	"sync"
	"sync/atomic"
)

// AtomicCount adds 1 to a shared counter n times, using workers goroutines. It returns
// the final count, which is n. A plain int counter would race, so use an atomic type.
// A workers value of 0 or less is treated as 1.
func AtomicCount(n, workers int) int64 {
	if workers < 1 {
		workers = 1
	}
	var count atomic.Int64
	var wg sync.WaitGroup
	for w := range workers {
		share := n / workers
		if w < n%workers {
			share++
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range share {
				count.Add(1)
			}
		}()
	}
	wg.Wait()
	return count.Load()
}
