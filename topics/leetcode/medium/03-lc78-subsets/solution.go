//go:build solution

package exercise

import "slices"

// Subsets returns every subset of nums (the power set), including the empty
// set. The order of the subsets does not matter. Each subset must be a
// separate slice: changing one must not change another.
// For example, Subsets([1 2]) contains [], [1], [2] and [1 2].
func Subsets(nums []int) [][]int {
	var result [][]int
	var path []int

	var dfs func(start int)
	dfs = func(start int) {
		// Clone is required: path is reused by the caller's loop below.
		result = append(result, slices.Clone(path))
		for i := start; i < len(nums); i++ {
			path = append(path, nums[i])
			dfs(i + 1)
			path = path[:len(path)-1]
		}
	}

	dfs(0)
	return result
}
