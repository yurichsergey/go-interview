//go:build solution

package exercise

import "sync"

// RunIndexed starts one goroutine per id, and each goroutine computes id*10. The
// result for ids[i] is at index i of the returned slice. Each goroutine must receive
// its id and its index as arguments, so that it does not depend on a shared loop
// variable.
func RunIndexed(ids []int) []int {
	out := make([]int, len(ids))
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func(i, id int) {
			defer wg.Done()
			out[i] = id * 10
		}(i, id)
	}
	wg.Wait()
	return out
}
