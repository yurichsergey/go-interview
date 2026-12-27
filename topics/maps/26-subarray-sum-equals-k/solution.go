//go:build solution

package exercise

// SubarraySumEquals returns how many contiguous, non-empty subarrays of nums
// have a sum equal to k. nums may contain negative numbers.
func SubarraySumEquals(nums []int, k int) int {
	count := 0
	prefix := 0
	seen := map[int]int{0: 1} // prefix sum -> how many times it has occurred
	for _, n := range nums {
		prefix += n
		// A subarray ending here sums to k when some earlier prefix equals prefix-k.
		count += seen[prefix-k]
		seen[prefix]++
	}
	return count
}
