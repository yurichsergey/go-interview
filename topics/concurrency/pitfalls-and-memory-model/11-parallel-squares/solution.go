//go:build solution

package exercise

import "sync"

// ParallelSquares returns the squares of xs, computed in one goroutine per element.
// Each goroutine must write only its own element of the result, so the goroutines
// share no variable that they write to.
func ParallelSquares(xs []int) []int {
	out := make([]int, len(xs))
	var wg sync.WaitGroup
	for i, x := range xs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = x * x
		}()
	}
	wg.Wait()
	return out
}
