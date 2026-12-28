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
