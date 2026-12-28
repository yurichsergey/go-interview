//go:build !solution

package exercise

// SpinLock is a mutual-exclusion lock that waits by polling. Its zero value is
// an unlocked lock.
type SpinLock struct{}

// Lock blocks until the lock is free, then takes it. It yields the processor
// between tries.
func (l *SpinLock) Lock() {
	// TODO: implement
}

// Unlock releases the lock.
func (l *SpinLock) Unlock() {
	// TODO: implement
}
