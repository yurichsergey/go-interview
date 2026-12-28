//go:build solution

package exercise

// MaxSlidingWindow returns the maximum of each window of k consecutive
// elements. The result has len(nums)-k+1 values. Assume 1 <= k <= len(nums).
// It must run in O(n) time, so do not scan each window from scratch.
// For example, [1 3 -1 -3 5 3 6 7] with k = 3 gives [3 3 5 5 6 7].
func MaxSlidingWindow(nums []int, k int) []int {
	var result []int
	var dq []int // indexes whose values are in decreasing order

	for i, v := range nums {
		for len(dq) > 0 && nums[dq[len(dq)-1]] <= v {
			dq = dq[:len(dq)-1]
		}
		dq = append(dq, i)

		if dq[0] <= i-k {
			dq = dq[1:]
		}

		if i >= k-1 {
			result = append(result, nums[dq[0]])
		}
	}
	return result
}
