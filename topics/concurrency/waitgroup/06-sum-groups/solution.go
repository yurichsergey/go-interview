//go:build solution

package exercise

import "sync"

// SumGroups returns the sum of each group. Each sum is computed in its own
// goroutine, and result[i] is the sum of groups[i]. For no groups it returns an
// empty, non-nil slice.
func SumGroups(groups [][]int) []int {
	sums := make([]int, len(groups)) // each goroutine writes only its own element

	var wg sync.WaitGroup
	for i, group := range groups {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, n := range group {
				sums[i] += n
			}
		}()
	}
	wg.Wait()
	return sums
}
