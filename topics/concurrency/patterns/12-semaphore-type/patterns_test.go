package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestSemaphoreTryAcquire(t *testing.T) {
	s := NewSemaphore(2)
	if !s.TryAcquire() {
		t.Fatal("TryAcquire failed with two free slots")
	}
	if !s.TryAcquire() {
		t.Fatal("TryAcquire failed with one free slot left")
	}
	if s.TryAcquire() {
		t.Error("TryAcquire succeeded with no free slot")
	}
	s.Release()
	if !s.TryAcquire() {
		t.Error("TryAcquire failed after Release")
	}
}

func TestSemaphoreLimitsConcurrency(t *testing.T) {
	const limit = 3
	s := NewSemaphore(limit)

	var inside, peak atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Acquire()
			defer s.Release()
			n := inside.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			inside.Add(-1)
		}()
	}
	wg.Wait()
	if peak.Load() > limit {
		t.Errorf("peak concurrency = %d, want at most %d", peak.Load(), limit)
	}
}
