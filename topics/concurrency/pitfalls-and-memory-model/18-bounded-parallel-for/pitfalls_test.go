package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestBoundedParallelRunsEachOnce(t *testing.T) {
	items := make([]int, 40)
	for i := range items {
		items[i] = i
	}
	var mu sync.Mutex
	seen := make(map[int]int)
	BoundedParallel(items, 4, func(n int) {
		mu.Lock()
		seen[n]++
		mu.Unlock()
	})
	if len(seen) != 40 {
		t.Errorf("f ran for %d distinct items, want 40", len(seen))
	}
	for n, c := range seen {
		if c != 1 {
			t.Errorf("item %d ran %d times, want 1", n, c)
		}
	}
}

func TestBoundedParallelLimit(t *testing.T) {
	const limit = 3
	items := make([]int, 30)

	var running, peak atomic.Int32
	BoundedParallel(items, limit, func(int) {
		n := running.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		running.Add(-1)
	})
	if peak.Load() > limit {
		t.Errorf("peak concurrency = %d, want at most %d", peak.Load(), limit)
	}
}

func TestBoundedParallelNoItems(t *testing.T) {
	BoundedParallel(nil, 2, func(int) { t.Error("f called for no items") })
}
