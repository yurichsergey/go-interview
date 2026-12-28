package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestMemoCacheComputesOnce(t *testing.T) {
	c := NewMemoCache()
	calls := 0
	compute := func() int {
		calls++
		return 42
	}
	if got := c.Get("answer", compute); got != 42 {
		t.Errorf("first Get = %d, want 42", got)
	}
	if got := c.Get("answer", compute); got != 42 {
		t.Errorf("second Get = %d, want 42", got)
	}
	if calls != 1 {
		t.Errorf("compute was called %d times, want 1", calls)
	}
}

func TestMemoCacheSeparatesKeys(t *testing.T) {
	c := NewMemoCache()
	if got := c.Get("a", func() int { return 1 }); got != 1 {
		t.Errorf("Get(a) = %d, want 1", got)
	}
	if got := c.Get("b", func() int { return 2 }); got != 2 {
		t.Errorf("Get(b) = %d, want 2", got)
	}
	if got := c.Get("a", func() int { t.Error("compute ran for a cached key"); return 0 }); got != 1 {
		t.Errorf("Get(a) again = %d, want 1", got)
	}
}

func TestMemoCacheConcurrentCallersComputeOnce(t *testing.T) {
	c := NewMemoCache()
	var calls atomic.Int32

	var wg sync.WaitGroup
	results := make([]int, 20)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = c.Get("key", func() int {
				calls.Add(1)
				return 7
			})
		}()
	}
	wg.Wait()

	if n := calls.Load(); n != 1 {
		t.Errorf("compute was called %d times, want 1", n)
	}
	for i, r := range results {
		if r != 7 {
			t.Errorf("caller %d got %d, want 7", i, r)
		}
	}
}
