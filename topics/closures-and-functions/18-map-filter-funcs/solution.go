//go:build solution

package exercise

// Map returns a new slice with f applied to each element of xs, in order. It does
// not change xs.
func Map(xs []int, f func(int) int) []int {
	out := make([]int, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// Filter returns a new slice with the elements of xs for which p returns true, in
// their original order. It does not change xs.
func Filter(xs []int, p func(int) bool) []int {
	var out []int
	for _, x := range xs {
		if p(x) {
			out = append(out, x)
		}
	}
	return out
}
