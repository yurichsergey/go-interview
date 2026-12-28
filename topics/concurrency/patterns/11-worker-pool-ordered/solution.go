//go:build solution

package exercise

import "sync"

// WorkerPool applies f to every job, using workers goroutines at the same time. The
// result for jobs[i] is at index i of the returned slice, so the order of the
// results matches the order of the jobs. A workers value of 0 or less is treated as 1.
func WorkerPool(jobs []int, workers int, f func(int) int) []int {
	if workers < 1 {
		workers = 1
	}
	results := make([]int, len(jobs))
	idx := make(chan int)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range idx {
				results[i] = f(jobs[i])
			}
		}()
	}

	for i := range jobs {
		idx <- i
	}
	close(idx)
	wg.Wait()
	return results
}
