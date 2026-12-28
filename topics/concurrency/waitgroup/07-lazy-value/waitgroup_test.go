package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestLazyComputesOnce(t *testing.T) {
	var calls atomic.Int32
	lazy := NewLazy(func() int {
		calls.Add(1)
		return 42
	})

	// Many goroutines ask for the value at the same time.
	var wg sync.WaitGroup
	results := make([]int, 20)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = lazy.Get()
		}()
	}
	wg.Wait()

	for i, got := range results {
		if got != 42 {
			t.Errorf("goroutine %d got %d, want 42", i, got)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("the function ran %d times, want 1", got)
	}
}

func TestLazyCachesValue(t *testing.T) {
	lazy := NewLazy(func() int { return 7 })
	if a, b := lazy.Get(), lazy.Get(); a != 7 || b != 7 {
		t.Errorf("Get() = %d, %d; want 7, 7", a, b)
	}
}
