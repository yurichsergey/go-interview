//go:build !solution

package exercise

// Reduce combines the elements of xs into one value. It starts with init and calls
// f(acc, x) for each element x in order, where acc is the value so far. It returns
// the final acc. For an empty xs it returns init.
func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	// TODO: implement
	return init
}
