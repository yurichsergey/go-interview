//go:build solution

package exercise

// FirstValue starts every function in fns at the same time, and returns the result of
// whichever finishes first. The other functions keep running, and their results are
// dropped. Their goroutines must not block forever after FirstValue returns. With no
// functions, FirstValue returns 0.
func FirstValue(fns ...func() int) int {
	if len(fns) == 0 {
		return 0
	}
	// The buffer has room for every result, so no goroutine blocks on the send
	// after FirstValue has returned.
	results := make(chan int, len(fns))
	for _, fn := range fns {
		go func() {
			results <- fn()
		}()
	}
	return <-results
}
