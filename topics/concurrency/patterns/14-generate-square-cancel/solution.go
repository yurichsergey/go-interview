//go:build solution

package exercise

// Generate sends the numbers 0 to n-1 on the returned channel, and then closes it.
// It stops early when done is closed, and then it closes the channel too, so the
// goroutine never leaks.
func Generate(done <-chan struct{}, n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := range n {
			select {
			case out <- i:
			case <-done:
				return
			}
		}
	}()
	return out
}

// Square reads numbers from in and sends their squares on the returned channel. It
// closes the output when in is closed. It also stops early when done is closed.
func Square(done <-chan struct{}, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			select {
			case out <- v * v:
			case <-done:
				return
			}
		}
	}()
	return out
}
