//go:build solution

package exercise

// Filter returns the elements of xs for which keep returns true, in their original
// order. It returns a new slice and does not change xs. When nothing matches, the
// result is an empty slice.
func Filter[T any](xs []T, keep func(T) bool) []T {
	out := make([]T, 0, len(xs))
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}
