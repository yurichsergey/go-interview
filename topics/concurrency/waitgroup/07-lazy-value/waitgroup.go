//go:build !solution

package exercise

// Lazy computes a value the first time Get is called, and returns the same
// value on every later call. The function passed to NewLazy runs at most once,
// even when Get is called from many goroutines at the same time.
type Lazy struct {
	f func() int
}

// NewLazy returns a Lazy that will compute its value with f.
func NewLazy(f func() int) *Lazy {
	return &Lazy{f: f}
}

// Get returns the value, computing it on the first call.
func (l *Lazy) Get() int {
	// TODO: implement
	return 0
}
