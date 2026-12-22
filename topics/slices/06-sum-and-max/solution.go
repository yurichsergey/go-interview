//go:build solution

package exercise

// Sum returns the sum of all elements. For an empty slice it returns 0.
func Sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Max returns the largest element and true.
// For an empty slice it returns 0 and false.
func Max(nums []int) (int, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	m := nums[0]
	for _, n := range nums[1:] {
		if n > m {
			m = n
		}
	}
	return m, true
}
