//go:build !solution

package exercise

// GoSafe runs f in a new goroutine and returns a channel that receives exactly
// one value when f ends. The value is nil if f returned normally, or the value
// passed to panic if f panicked. A panic in f must not crash the program.
func GoSafe(f func()) <-chan any {
	// TODO: implement
	return nil
}
