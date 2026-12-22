//go:build solution

package exercise

// MaxSubarray returns the largest sum of any contiguous, non-empty
// sub-slice of nums. nums is not empty.
// For example, [-2 1 -3 4 -1 2 1 -5 4] gives 6 (from [4 -1 2 1]).
func MaxSubarray(nums []int) int {
	best := nums[0]
	cur := nums[0]
	for _, v := range nums[1:] {
		cur = max(v, cur+v)
		best = max(best, cur)
	}
	return best
}

// MaxSlidingWindow returns the maximum of each window of k consecutive
// elements. The result has len(nums)-k+1 values. Assume 1 <= k <= len(nums).
// It must run in O(n) time, so do not scan each window from scratch.
// For example, [1 3 -1 -3 5 3 6 7] with k = 3 gives [3 3 5 5 6 7].
func MaxSlidingWindow(nums []int, k int) []int {
	var result []int
	// dq holds indexes into nums. Their values are kept in decreasing order,
	// so the front of dq is always the index of the current window's maximum.
	var dq []int

	for i, v := range nums {
		for len(dq) > 0 && nums[dq[len(dq)-1]] <= v {
			dq = dq[:len(dq)-1]
		}
		dq = append(dq, i)

		// Drop the front index once it falls out of the window.
		if dq[0] <= i-k {
			dq = dq[1:]
		}

		if i >= k-1 {
			result = append(result, nums[dq[0]])
		}
	}
	return result
}
