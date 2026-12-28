//go:build !solution

package exercise

// ParallelSum adds up xs by splitting it into parts chunks, and summing each chunk in
// its own goroutine. The chunks are as equal in size as possible. If parts is more
// than len(xs), the extra chunks are empty. A parts value of 0 or less is treated as
// 1. The total is the same as a plain loop.
func ParallelSum(xs []int, parts int) int {
	// TODO: implement
	return 0
}
