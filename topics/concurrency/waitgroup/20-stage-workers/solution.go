//go:build solution

package exercise

import "sync"

// Stage is a pipeline stage with several workers. `workers` goroutines read
// from in, apply f to each value, and send the result to the returned channel.
// The values may come out in any order. The returned channel must be closed
// only after every worker has finished, because a worker that is still running
// would otherwise send on a closed channel and crash the program. Stage
// returns immediately.
func Stage(in <-chan int, workers int, f func(int) int) <-chan int {
	out := make(chan int)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range in {
				out <- f(v)
			}
		}()
	}

	// One goroutine closes out, and only after every worker has returned.
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
