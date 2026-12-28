//go:build solution

package exercise

import "sort"

// TopKFrequent returns the k values that appear most often in nums, most
// frequent first. Values with the same count are ordered by value, smallest
// first. If k is larger than the number of distinct values, it returns all of
// them. For k <= 0 it returns an empty, non-nil slice.
func TopKFrequent(nums []int, k int) []int {
	counts := make(map[int]int)
	for _, n := range nums {
		counts[n]++
	}

	vals := make([]int, 0, len(counts))
	for v := range counts {
		vals = append(vals, v)
	}
	sort.Slice(vals, func(i, j int) bool {
		a, b := vals[i], vals[j]
		if counts[a] != counts[b] {
			return counts[a] > counts[b]
		}
		return a < b
	})

	if k < 0 {
		k = 0
	}
	if k > len(vals) {
		k = len(vals)
	}
	return vals[:k]
}
