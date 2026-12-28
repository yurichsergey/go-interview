//go:build !solution

package exercise

// RunAll calls f(0), f(1), ..., f(n-1), each in its own goroutine, and returns
// after all of them have returned. Tasks may block, so RunAll must not limit
// how many of them run at once.
func RunAll(n int, f func(i int)) {
	// TODO: implement
}
