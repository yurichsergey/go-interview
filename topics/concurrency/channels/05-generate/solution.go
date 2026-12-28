//go:build solution

package exercise

// Generate returns a channel that sends the integers 0, 1, ..., n-1 in order,
// then closes the channel. For n <= 0 it sends nothing and closes at once.
// Each send happens in a goroutine, so Generate returns immediately.
func Generate(n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := range n {
			out <- i
		}
	}()
	return out
}
