//go:build solution

package exercise

import "sync"

// Merge forwards every value from all the input channels to one output channel, in
// the order they arrive. The output is closed after every input is closed. With no
// inputs, the output is closed at once.
func Merge(chans ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, c := range chans {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range c {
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
