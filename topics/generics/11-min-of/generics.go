//go:build !solution

package exercise

import "cmp"

// MinOf returns the smallest value in xs. The second result is false when xs is
// empty, and then the first result is the zero value of T.
func MinOf[T cmp.Ordered](xs []T) (T, bool) {
	// TODO: implement
	var zero T
	return zero, false
}
