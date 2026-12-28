//go:build solution

package exercise

// Squares returns the squares of 0 to n-1, in order: Squares(4) is [0 1 4 9]. For
// n of 0 or less it returns an empty slice.
func Squares(n int) []int {
	out := make([]int, 0, max(n, 0))
	for i := range n {
		out = append(out, i*i)
	}
	return out
}
