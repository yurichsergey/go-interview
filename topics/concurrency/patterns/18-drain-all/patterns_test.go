package exercise

import (
	"sync/atomic"
	"testing"
)

func TestDrainAllSumsEverything(t *testing.T) {
	in := make(chan int)
	go func() {
		defer close(in)
		for i := 1; i <= 100; i++ {
			in <- i
		}
	}()

	var sum atomic.Int64
	DrainAll(in, 4, func(v int) {
		sum.Add(int64(v))
	})
	if sum.Load() != 5050 {
		t.Errorf("DrainAll summed %d, want 5050", sum.Load())
	}
}

func TestDrainAllWaitsForWork(t *testing.T) {
	in := make(chan int, 3)
	in <- 1
	in <- 2
	in <- 3
	close(in)

	var calls atomic.Int32
	DrainAll(in, 2, func(int) {
		calls.Add(1)
	})
	if calls.Load() != 3 {
		t.Errorf("f was called %d times when DrainAll returned, want 3", calls.Load())
	}
}
