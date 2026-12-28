//go:build solution

package exercise

import "sync"

// TryWithLock runs f while holding mu, if mu is free. It returns true if it ran
// f. If mu is already held, it does not call f, does not wait, and returns
// false. The lock is released even if f panics.
func TryWithLock(mu *sync.Mutex, f func()) bool {
	if !mu.TryLock() {
		return false
	}
	defer mu.Unlock()
	f()
	return true
}
