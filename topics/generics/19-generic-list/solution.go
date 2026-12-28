//go:build solution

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
	l.head = &node[T]{val: v, next: l.head}
	l.size++
}

// Len returns the number of values in the list.
func (l *List[T]) Len() int {
	return l.size
}

// ToSlice returns the values from front to back. An empty list gives an empty slice.
func (l *List[T]) ToSlice() []T {
	out := make([]T, 0, l.size)
	for n := l.head; n != nil; n = n.next {
		out = append(out, n.val)
	}
	return out
}
