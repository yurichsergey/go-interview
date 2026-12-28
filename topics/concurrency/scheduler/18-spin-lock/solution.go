//go:build solution

package exercise

import (
	"runtime"
	"sync/atomic"
)

// SpinLock is a mutual-exclusion lock that waits by polling. Its zero value is
// an unlocked lock.
type SpinLock struct {
	state atomic.Bool
}

// Lock blocks until the lock is free, then takes it. It yields the processor
// between tries.
func (l *SpinLock) Lock() {
	for !l.state.CompareAndSwap(false, true) {
		runtime.Gosched()
	}
}

// Unlock releases the lock.
func (l *SpinLock) Unlock() {
	l.state.Store(false)
}
