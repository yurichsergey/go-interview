//go:build solution

package exercise

// Reverse returns a new slice with the elements of xs in reverse order. It does not
// change xs. For a nil or empty slice it returns an empty slice.
func Reverse(xs []int) []int {
	out := make([]int, len(xs))
	for i, x := range xs {
		out[len(xs)-1-i] = x
	}
	return out
}
