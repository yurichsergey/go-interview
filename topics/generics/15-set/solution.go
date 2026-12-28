//go:build solution

package exercise

// Set is a collection of distinct values of type T. Use NewSet to create one.
type Set[T comparable] struct {
	items map[T]struct{}
}

// NewSet returns an empty set.
func NewSet[T comparable]() *Set[T] {
	return &Set[T]{items: make(map[T]struct{})}
}

// Add puts v in the set. Adding a value that is already present changes nothing.
func (s *Set[T]) Add(v T) {
	s.items[v] = struct{}{}
}

// Has reports whether v is in the set.
func (s *Set[T]) Has(v T) bool {
	_, ok := s.items[v]
	return ok
}

// Len returns the number of distinct values in the set.
func (s *Set[T]) Len() int {
	return len(s.items)
}
