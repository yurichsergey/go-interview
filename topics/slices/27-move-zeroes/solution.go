//go:build solution

package exercise

// MoveZeroes moves all zeros to the end of nums, in place.
// The order of the non-zero elements must be kept.
// Use O(1) extra memory. For example, [0 1 0 3 12] becomes [1 3 12 0 0].
func MoveZeroes(nums []int) {
	n := 0
	for _, v := range nums {
		if v != 0 {
			nums[n] = v
			n++
		}
	}
	for i := n; i < len(nums); i++ {
		nums[i] = 0
	}
}
