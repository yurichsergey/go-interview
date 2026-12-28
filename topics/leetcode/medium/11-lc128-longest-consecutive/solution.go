//go:build solution

package exercise

// LongestConsecutive returns the length of the longest run of consecutive integers that
// appear in nums, in any order. For example, [100, 4, 200, 1, 3, 2] has the run 1, 2, 3,
// 4, so the answer is 4. It must run in O(n) time.
func LongestConsecutive(nums []int) int {
	set := make(map[int]struct{}, len(nums))
	for _, n := range nums {
		set[n] = struct{}{}
	}
	best := 0
	for n := range set {
		// Start counting only at the beginning of a run, so each run is walked once.
		if _, ok := set[n-1]; ok {
			continue
		}
		length := 1
		for _, ok := set[n+length]; ok; _, ok = set[n+length] {
			length++
		}
		best = max(best, length)
	}
	return best
}
