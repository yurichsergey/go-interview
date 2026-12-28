//go:build solution

package exercise

import "sort"

// LengthOfLIS returns the length of the longest strictly increasing subsequence of nums.
// A subsequence keeps the original order but may skip values. It must run in O(n log n)
// time.
func LengthOfLIS(nums []int) int {
	// tails[k] is the smallest value that ends an increasing subsequence of length k+1.
	// tails stays sorted, so each new value is placed by binary search.
	var tails []int
	for _, x := range nums {
		i := sort.SearchInts(tails, x)
		if i == len(tails) {
			tails = append(tails, x)
		} else {
			tails[i] = x
		}
	}
	return len(tails)
}
