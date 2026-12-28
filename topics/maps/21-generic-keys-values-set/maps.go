//go:build !solution

package exercise

// Keys returns the keys of m in no particular order. For a nil map it returns
// an empty, non-nil slice.
func Keys[K comparable, V any](m map[K]V) []K {
	// TODO: implement
	return nil
}

// Values returns the values of m in no particular order. For a nil map it
// returns an empty, non-nil slice.
func Values[K comparable, V any](m map[K]V) []V {
	// TODO: implement
	return nil
}

// Set is a set of comparable values, stored as a map with empty struct values.
// Create it with NewSet. A nil Set panics on Add.
type Set[T comparable] map[T]struct{}

// NewSet returns a new set that contains items. Duplicate items are fine.
func NewSet[T comparable](items ...T) Set[T] {
	// TODO: implement
	return nil
}

// Add puts v in the set.
func (s Set[T]) Add(v T) {
	// TODO: implement
}

// Has reports whether v is in the set.
func (s Set[T]) Has(v T) bool {
	// TODO: implement
	return false
}

// Len returns the number of distinct values in the set.
func (s Set[T]) Len() int {
	// TODO: implement
	return 0
}
