//go:build !solution

package exercise

// Repeat returns a function that applies f to its argument n times. For n of 0 or
// less, the returned function returns its argument unchanged.
func Repeat(f func(int) int, n int) func(int) int {
	// TODO: implement
	return func(x int) int { return x }
}
