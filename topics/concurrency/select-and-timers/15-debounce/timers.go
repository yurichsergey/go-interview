//go:build !solution

package exercise

import "time"

// Debounce forwards a value from in only after no new value has arrived for the
// duration quiet. Each new value restarts the wait, so a burst of values gives one
// output: the last value of the burst. When in is closed, Debounce forwards the
// value that is still waiting, if any, and then closes its output.
func Debounce(in <-chan int, quiet time.Duration) <-chan int {
	// TODO: implement
	out := make(chan int)
	close(out)
	return out
}
