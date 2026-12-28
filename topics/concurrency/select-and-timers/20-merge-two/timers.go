//go:build !solution

package exercise

// Merge forwards every value from a and b to the returned channel, in the order they
// arrive. The returned channel is closed after both a and b are closed.
func Merge(a, b <-chan int) <-chan int {
	// TODO: implement
	out := make(chan int)
	close(out)
	return out
}
