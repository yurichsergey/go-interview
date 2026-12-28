package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestAtomicMaxRaisesValue(t *testing.T) {
	var v atomic.Int64
	AtomicMax(&v, 5)
	AtomicMax(&v, 9)
	if got := v.Load(); got != 9 {
		t.Errorf("after AtomicMax 5 and 9, value = %d, want 9", got)
	}
}

func TestAtomicMaxKeepsLargerValue(t *testing.T) {
	var v atomic.Int64
	v.Store(10)
	AtomicMax(&v, 3)
	AtomicMax(&v, 10)
	if got := v.Load(); got != 10 {
		t.Errorf("after AtomicMax 3 and 10 on 10, value = %d, want 10", got)
	}
}

func TestAtomicMaxConcurrent(t *testing.T) {
	var v atomic.Int64
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 500 {
				AtomicMax(&v, int64(g*500+i))
			}
		}()
	}
	wg.Wait()

	if got := v.Load(); got != 8*500-1 {
		t.Errorf("final value = %d, want %d", got, 8*500-1)
	}
}
