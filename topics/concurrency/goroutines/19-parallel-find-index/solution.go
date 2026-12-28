//go:build solution

package exercise

import "sync"

// ParallelFindIndex returns the smallest index i where pred(nums[i]) is true,
// or -1 if there is no such index. It splits nums into `workers` chunks
// (workers is at least 1), searches each chunk in its own goroutine, and
// combines the results. The answer must be the smallest index overall, even
// when a later chunk finds a match first.
func ParallelFindIndex(nums []int, pred func(int) bool, workers int) int {
	chunk := (len(nums) + workers - 1) / workers
	found := make([]int, workers) // first match in each chunk, or -1
	for w := range found {
		found[w] = -1
	}

	var wg sync.WaitGroup
	for w := range workers {
		start := min(w*chunk, len(nums))
		end := min(start+chunk, len(nums))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := start; i < end; i++ {
				if pred(nums[i]) {
					found[w] = i
					return
				}
			}
		}()
	}
	wg.Wait()

	// Chunks are in index order, so the first chunk with a match has the
	// smallest index.
	for _, i := range found {
		if i != -1 {
			return i
		}
	}
	return -1
}
