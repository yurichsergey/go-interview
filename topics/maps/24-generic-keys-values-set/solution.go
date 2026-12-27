//go:build solution

package exercise

// Keys returns the keys of m in no particular order. For a nil map it returns
// an empty, non-nil slice.
func Keys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Values returns the values of m in no particular order. For a nil map it
// returns an empty, non-nil slice.
func Values[K comparable, V any](m map[K]V) []V {
	vals := make([]V, 0, len(m))
	for _, v := range m {
		vals = append(vals, v)
	}
	return vals
}

// Set is a set of comparable values, stored as a map with empty struct values.
// Create it with NewSet. A nil Set panics on Add.
type Set[T comparable] map[T]struct{}

// NewSet returns a new set that contains items. Duplicate items are fine.
func NewSet[T comparable](items ...T) Set[T] {
	s := make(Set[T], len(items))
	for _, v := range items {
		s[v] = struct{}{}
	}
	return s
}

// Add puts v in the set.
func (s Set[T]) Add(v T) {
	s[v] = struct{}{}
}

// Has reports whether v is in the set.
func (s Set[T]) Has(v T) bool {
	_, ok := s[v]
	return ok
}

// Len returns the number of distinct values in the set.
func (s Set[T]) Len() int {
	return len(s)
}
