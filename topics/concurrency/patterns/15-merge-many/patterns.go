//go:build !solution

package exercise

// Merge forwards every value from all the input channels to one output channel, in
// the order they arrive. The output is closed after every input is closed. With no
// inputs, the output is closed at once.
func Merge(chans ...<-chan int) <-chan int {
	// TODO: implement
	out := make(chan int)
	close(out)
	return out
}
