package exercise

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunAllCallsEachIndexOnce(t *testing.T) {
	const n = 8
	seen := make([]atomic.Int32, n)
	RunAll(n, func(i int) {
		seen[i].Add(1)
	})
	for i := range seen {
		if got := seen[i].Load(); got != 1 {
			t.Errorf("f(%d) was called %d times, want 1", i, got)
		}
	}
}

func TestRunAllStartsEveryTaskAtOnce(t *testing.T) {
	prev := runtime.GOMAXPROCS(1) // one P: a pool that is sized by GOMAXPROCS would stop here
	defer runtime.GOMAXPROCS(prev)

	const n = 10
	var started sync.WaitGroup
	started.Add(n)
	var ran atomic.Int32

	done := make(chan struct{})
	go func() {
		RunAll(n, func(int) {
			ran.Add(1)
			started.Done()
			started.Wait() // returns only when all n tasks have started
		})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("RunAll did not finish: the tasks could not all start at once")
	}
	if got := ran.Load(); got != n {
		t.Errorf("%d tasks ran, want %d", got, n)
	}
}
