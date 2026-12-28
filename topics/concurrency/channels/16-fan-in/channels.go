//go:build !solution

package exercise

// FanIn merges the values from all the input channels into one output
// channel. The values may arrive in any order. The output is closed after
// every input channel has been closed and drained. With no inputs, the output
// is closed at once.
func FanIn(chs ...<-chan int) <-chan int {
	// TODO: implement
	return nil
}
