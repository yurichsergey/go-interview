//go:build !solution

package exercise

// Must returns v when err is nil. Otherwise it panics with err. Use it in setup
// code, where an error means the program cannot continue.
func Must[T any](v T, err error) T {
	// TODO: implement
	var zero T
	return zero
}
