//go:build !solution

package exercise

// Once returns a function that calls f the first time it is called, and does nothing
// on every later call. It is not safe for concurrent use.
func Once(f func()) func() {
	// TODO: implement
	return func() {}
}
