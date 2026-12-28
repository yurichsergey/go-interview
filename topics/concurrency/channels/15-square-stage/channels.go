//go:build !solution

package exercise

// Square is a pipeline stage. It reads values from in, sends the square of
// each one to the returned channel in the same order, and closes the returned
// channel when in is closed.
func Square(in <-chan int) <-chan int {
	// TODO: implement
	return nil
}
