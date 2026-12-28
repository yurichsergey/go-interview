//go:build solution

package exercise

// Concat returns a new slice holding the values of a followed by the values of b.
// The result has its own array, so changing it does not change a or b, and
// changing a or b later does not change the result.
func Concat(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b))
	out = append(out, a...)
	out = append(out, b...)
	return out
}
