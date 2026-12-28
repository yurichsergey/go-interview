//go:build solution

package exercise

// TwoSum finds two indices i < j with nums[i] + nums[j] == target. It returns
// the pair with the smallest j, and for that j the smallest i. If no pair
// exists it returns -1, -1, false.
func TwoSum(nums []int, target int) (int, int, bool) {
	seen := make(map[int]int) // value -> index where it was first seen
	for j, n := range nums {
		if i, ok := seen[target-n]; ok {
			return i, j, true
		}
		seen[n] = j
	}
	return -1, -1, false
}
