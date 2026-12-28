//go:build solution

package exercise

// ProductExceptSelf returns a slice where out[i] is the product of every element of nums
// except nums[i]. It must not use division, and it must run in O(n) time. The result
// does not count as extra space.
func ProductExceptSelf(nums []int) []int {
	out := make([]int, len(nums))
	prefix := 1
	for i, n := range nums {
		out[i] = prefix
		prefix *= n
	}
	suffix := 1
	for i := len(nums) - 1; i >= 0; i-- {
		out[i] *= suffix
		suffix *= nums[i]
	}
	return out
}
