package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGroupSharesOneCall(t *testing.T) {
	var g Group
	var runs atomic.Int32
	slow := func() int {
		runs.Add(1)
		time.Sleep(100 * time.Millisecond)
		return 7
	}

	var wg sync.WaitGroup
	results := make([]int, 5)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = g.Do("key", slow)
		}()
	}
	wg.Wait()

	for i, r := range results {
		if r != 7 {
			t.Errorf("caller %d got %d, want 7", i, r)
		}
	}
	if runs.Load() != 1 {
		t.Errorf("fn ran %d times for concurrent calls with one key, want 1", runs.Load())
	}
}

func TestGroupDifferentKeys(t *testing.T) {
	var g Group
	a := g.Do("a", func() int { return 1 })
	b := g.Do("b", func() int { return 2 })
	if a != 1 || b != 2 {
		t.Errorf("Do(a), Do(b) = %d, %d; want 1, 2", a, b)
	}
}
