//go:build solution

package exercise

// GoSafe runs f in a new goroutine and returns a channel that receives exactly
// one value when f ends. The value is nil if f returned normally, or the value
// passed to panic if f panicked. A panic in f must not crash the program.
func GoSafe(f func()) <-chan any {
	// The buffer lets the goroutine send and exit even if nobody reads the channel.
	out := make(chan any, 1)
	go func() {
		// recover returns nil when there was no panic.
		defer func() { out <- recover() }()
		f()
	}()
	return out
}
