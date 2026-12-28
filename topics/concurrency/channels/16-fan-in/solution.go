//go:build solution

package exercise

import "sync"

// FanIn merges the values from all the input channels into one output
// channel. The values may arrive in any order. The output is closed after
// every input channel has been closed and drained. With no inputs, the output
// is closed at once.
func FanIn(chs ...<-chan int) <-chan int {
	out := make(chan int)

	var wg sync.WaitGroup
	for _, ch := range chs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range ch {
				out <- v
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
