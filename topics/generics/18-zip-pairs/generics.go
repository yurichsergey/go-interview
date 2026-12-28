//go:build !solution

package exercise

// Pair holds one value of each type.
type Pair[A, B any] struct {
	First  A
	Second B
}

// Zip pairs up the elements of as and bs by position. The result has as many pairs
// as the shorter slice, and the extra elements of the longer slice are dropped.
func Zip[A, B any](as []A, bs []B) []Pair[A, B] {
	// TODO: implement
	return nil
}
