//go:build !solution

package exercise

// ParallelFindIndex returns the smallest index i where pred(nums[i]) is true,
// or -1 if there is no such index. It splits nums into `workers` chunks
// (workers is at least 1), searches each chunk in its own goroutine, and
// combines the results. The answer must be the smallest index overall, even
// when a later chunk finds a match first.
func ParallelFindIndex(nums []int, pred func(int) bool, workers int) int {
	// TODO: implement
	return -1
}
