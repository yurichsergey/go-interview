//go:build solution

package exercise

import "cmp"

// MinOf returns the smallest value in xs. The second result is false when xs is
// empty, and then the first result is the zero value of T.
func MinOf[T cmp.Ordered](xs []T) (T, bool) {
	var zero T
	if len(xs) == 0 {
		return zero, false
	}
	m := xs[0]
	for _, x := range xs[1:] {
		if x < m {
			m = x
		}
	}
	return m, true
}
