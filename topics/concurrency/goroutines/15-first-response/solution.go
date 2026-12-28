//go:build solution

package exercise

// FirstResponse runs every function in its own goroutine and returns the
// result of the one that finishes first. For no functions it returns "".
//
// The slower functions must not leak. FirstResponse returns without waiting
// for them, but they must still be able to finish (send their result and
// exit) even though nothing reads it.
func FirstResponse(fns ...func() string) string {
	if len(fns) == 0 {
		return ""
	}
	// The buffer has room for every result, so a slow goroutine can send and
	// exit even after FirstResponse has returned.
	results := make(chan string, len(fns))
	for _, fn := range fns {
		go func() {
			results <- fn()
		}()
	}
	return <-results
}
