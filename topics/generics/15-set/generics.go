//go:build !solution

package exercise

// Set is a collection of distinct values of type T. Use NewSet to create one.
type Set[T comparable] struct {
	items map[T]struct{}
}

// NewSet returns an empty set.
func NewSet[T comparable]() *Set[T] {
	// TODO: implement
	return &Set[T]{}
}

// Add puts v in the set. Adding a value that is already present changes nothing.
func (s *Set[T]) Add(v T) {
	// TODO: implement
}

// Has reports whether v is in the set.
func (s *Set[T]) Has(v T) bool {
	// TODO: implement
	return false
}

// Len returns the number of distinct values in the set.
func (s *Set[T]) Len() int {
	// TODO: implement
	return 0
}
