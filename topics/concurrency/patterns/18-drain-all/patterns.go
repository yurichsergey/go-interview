//go:build !solution

package exercise

// DrainAll calls f for every value received from in, using workers goroutines at the
// same time. It returns after in is closed and every call to f has finished. A workers
// value of 0 or less is treated as 1.
func DrainAll(in <-chan int, workers int, f func(int)) {
	// TODO: implement
}
