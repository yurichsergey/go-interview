//go:build solution

package exercise

// TwoSumSorted finds indices i < j with numbers[i] + numbers[j] == target. The input is
// sorted in ascending order. It returns the pair and true, or -1, -1, false when no pair
// exists. It must use O(1) extra space.
func TwoSumSorted(numbers []int, target int) (int, int, bool) {
	i, j := 0, len(numbers)-1
	for i < j {
		sum := numbers[i] + numbers[j]
		switch {
		case sum == target:
			return i, j, true
		case sum < target:
			i++
		default:
			j--
		}
	}
	return -1, -1, false
}
