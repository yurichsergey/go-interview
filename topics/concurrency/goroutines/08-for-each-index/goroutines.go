//go:build !solution

package exercise

// ForEachIndex calls f(i) for every i in [0, n). Each call runs in its own
// goroutine, so the calls may run in any order and at the same time.
// ForEachIndex returns only after all the calls have finished.
func ForEachIndex(n int, f func(i int)) {
	// TODO: implement
}
