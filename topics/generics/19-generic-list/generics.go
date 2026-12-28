//go:build !solution

package exercise

// List is a singly linked list of values of type T. The zero value is an empty list.
type List[T any] struct {
	head *node[T]
	size int
}

type node[T any] struct {
	val  T
	next *node[T]
}

// PushFront adds v at the front of the list.
func (l *List[T]) PushFront(v T) {
	// TODO: implement
}

// Len returns the number of values in the list.
func (l *List[T]) Len() int {
	// TODO: implement
	return 0
}

// ToSlice returns the values from front to back. An empty list gives an empty slice.
func (l *List[T]) ToSlice() []T {
	// TODO: implement
	return nil
}
