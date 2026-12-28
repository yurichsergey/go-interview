//go:build solution

package exercise

import "sync"

// ParallelSum adds up xs by splitting it into parts chunks, and summing each chunk in
// its own goroutine. The chunks are as equal in size as possible. If parts is more
// than len(xs), the extra chunks are empty. A parts value of 0 or less is treated as
// 1. The total is the same as a plain loop.
func ParallelSum(xs []int, parts int) int {
	if parts < 1 {
		parts = 1
	}
	sums := make([]int, parts)
	var wg sync.WaitGroup
	for p := range parts {
		start := len(xs) * p / parts
		end := len(xs) * (p + 1) / parts
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, x := range xs[start:end] {
				sums[p] += x
			}
		}()
	}
	wg.Wait()

	total := 0
	for _, s := range sums {
		total += s
	}
	return total
}
