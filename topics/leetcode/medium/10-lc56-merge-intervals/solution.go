//go:build solution

package exercise

import (
	"slices"
)

// Merge merges the intervals that overlap or touch, and returns the result sorted by
// start. An interval is [start, end]. Intervals [1,4] and [4,5] touch, so they merge.
// Merge does not change the input.
func Merge(intervals [][2]int) [][2]int {
	sorted := slices.Clone(intervals)
	slices.SortFunc(sorted, func(a, b [2]int) int { return a[0] - b[0] })

	var out [][2]int
	for _, iv := range sorted {
		if n := len(out); n > 0 && iv[0] <= out[n-1][1] {
			out[n-1][1] = max(out[n-1][1], iv[1])
			continue
		}
		out = append(out, iv)
	}
	return out
}
