//go:build !solution

package exercise

// Map returns a new slice with f applied to every element of s.
func Map[T, U any](s []T, f func(T) U) []U {
	// TODO: implement
	return nil
}

// Filter returns a new slice with only the elements of s for which pred is true.
// The order is preserved and s is not modified.
func Filter[T any](s []T, pred func(T) bool) []T {
	// TODO: implement
	return nil
}

// Reduce folds s from left to right: it starts with init and combines it with
// each element using f. For example, summing with f = add gives the total.
func Reduce[T, A any](s []T, init A, f func(acc A, v T) A) A {
	// TODO: implement
	var zero A
	return zero
}
