package exercise

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestSpinLockProtectsCounter(t *testing.T) {
	var l SpinLock
	counter := 0

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				l.Lock()
				v := counter
				runtime.Gosched() // lets other goroutines run inside the critical section
				counter = v + 1
				l.Unlock()
			}
		}()
	}
	wg.Wait()

	if counter != 2000 {
		t.Errorf("counter = %d, want 2000", counter)
	}
}

func TestSpinLockBlocksUntilUnlock(t *testing.T) {
	var l SpinLock
	l.Lock()

	acquired := make(chan struct{})
	go func() {
		l.Lock()
		close(acquired)
		l.Unlock()
	}()

	select {
	case <-acquired:
		t.Fatal("Lock returned while the lock was still held")
	case <-time.After(50 * time.Millisecond):
	}

	l.Unlock()
	select {
	case <-acquired:
	case <-time.After(time.Second):
		t.Fatal("Lock did not return after Unlock")
	}
}
