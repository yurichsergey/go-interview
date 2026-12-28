//go:build solution

package exercise

// MinOf returns the smallest of first and rest. It takes at least one value, so
// there is always an answer.
func MinOf(first int, rest ...int) int {
	m := first
	for _, v := range rest {
		if v < m {
			m = v
		}
	}
	return m
}
