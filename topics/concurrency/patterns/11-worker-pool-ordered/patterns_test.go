package exercise

import (
	"slices"
	"sync/atomic"
	"testing"
)

func TestWorkerPoolKeepsOrder(t *testing.T) {
	jobs := []int{1, 2, 3, 4, 5, 6, 7}
	got := WorkerPool(jobs, 3, func(n int) int { return n * n })
	want := []int{1, 4, 9, 16, 25, 36, 49}
	if !slices.Equal(got, want) {
		t.Errorf("WorkerPool() = %v, want %v", got, want)
	}
}

func TestWorkerPoolEmpty(t *testing.T) {
	if got := WorkerPool(nil, 4, func(n int) int { return n }); len(got) != 0 {
		t.Errorf("WorkerPool(nil) = %v, want empty", got)
	}
}

func TestWorkerPoolRunsEveryJob(t *testing.T) {
	var calls atomic.Int64
	jobs := make([]int, 50)
	WorkerPool(jobs, 0, func(n int) int {
		calls.Add(1)
		return n
	})
	if calls.Load() != 50 {
		t.Errorf("f was called %d times, want 50", calls.Load())
	}
}
