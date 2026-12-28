//go:build !solution

package exercise

// Memoize returns a function that gives the same results as f, but calls f at most
// once for each argument. Later calls with the same argument return the saved result.
func Memoize(f func(int) int) func(int) int {
	// TODO: implement
	return f
}
