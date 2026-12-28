//go:build solution

package exercise

// Search returns the index of target in nums, which is sorted in ascending order and has
// no duplicates. It returns -1 when target is not present. It must run in O(log n).
func Search(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		switch {
		case nums[mid] == target:
			return mid
		case nums[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}
