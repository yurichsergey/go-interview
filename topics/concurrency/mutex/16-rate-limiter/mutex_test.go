package exercise

import (
	"sync"
	"testing"
	"time"
)

func TestLimiterStartsWithFullBucket(t *testing.T) {
	t0 := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	l := NewLimiter(1, 3, t0)
	for i := range 3 {
		if !l.Allow(t0) {
			t.Fatalf("call %d within the burst was refused", i+1)
		}
	}
	if l.Allow(t0) {
		t.Error("call after the burst was allowed without any time passing")
	}
}

func TestLimiterRefillsOverTime(t *testing.T) {
	t0 := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	l := NewLimiter(2, 2, t0) // two tokens per second
	l.Allow(t0)
	l.Allow(t0)

	if l.Allow(t0.Add(300 * time.Millisecond)) {
		t.Error("allowed after 300ms, when only 0.6 of a token was earned")
	}
	if !l.Allow(t0.Add(600 * time.Millisecond)) {
		t.Error("refused at 600ms, when a token was earned")
	}
}

func TestLimiterBucketCapsAtBurst(t *testing.T) {
	t0 := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	l := NewLimiter(10, 2, t0)
	later := t0.Add(time.Hour) // far more tokens than the burst

	allowed := 0
	for range 5 {
		if l.Allow(later) {
			allowed++
		}
	}
	if allowed != 2 {
		t.Errorf("after a long wait, %d calls were allowed, want 2 (the burst)", allowed)
	}
}

func TestLimiterEarlierTimeAddsNoTokens(t *testing.T) {
	t0 := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	l := NewLimiter(1, 1, t0)
	if !l.Allow(t0) {
		t.Fatal("first call was refused")
	}
	if l.Allow(t0.Add(-time.Hour)) {
		t.Error("a call with an earlier time was allowed")
	}
}

func TestLimiterConcurrentCallsSpendEachTokenOnce(t *testing.T) {
	t0 := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	l := NewLimiter(0, 50, t0) // no refill: exactly 50 tokens in total

	var mu sync.Mutex
	allowed := 0
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				if l.Allow(t0) {
					mu.Lock()
					allowed++
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()

	if allowed != 50 {
		t.Errorf("%d calls were allowed, want exactly 50", allowed)
	}
}
