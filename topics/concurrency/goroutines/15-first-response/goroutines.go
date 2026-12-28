//go:build !solution

package exercise

// FirstResponse runs every function in its own goroutine and returns the
// result of the one that finishes first. For no functions it returns "".
//
// The slower functions must not leak. FirstResponse returns without waiting
// for them, but they must still be able to finish (send their result and
// exit) even though nothing reads it.
func FirstResponse(fns ...func() string) string {
	// TODO: implement
	return ""
}
