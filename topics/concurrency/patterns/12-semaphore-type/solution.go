//go:build solution

package exercise

// Semaphore lets at most n holders be inside at the same time. Create one with
// NewSemaphore. The zero value is not usable.
type Semaphore struct {
	ch chan struct{}
}

// NewSemaphore returns a semaphore with n slots.
func NewSemaphore(n int) *Semaphore {
	return &Semaphore{ch: make(chan struct{}, n)}
}

// Acquire takes a slot, and waits until one is free.
func (s *Semaphore) Acquire() {
	s.ch <- struct{}{}
}

// Release gives back a slot. It must follow an Acquire.
func (s *Semaphore) Release() {
	<-s.ch
}

// TryAcquire takes a slot if one is free right now. It reports whether it took one.
// It never waits.
func (s *Semaphore) TryAcquire() bool {
	select {
	case s.ch <- struct{}{}:
		return true
	default:
		return false
	}
}
