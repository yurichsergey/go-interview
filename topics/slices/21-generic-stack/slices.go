//go:build !solution

package exercise

// Stack is a LIFO stack. The zero value is an empty stack ready to use.
// Store the elements in a field named items.
type Stack[T any] struct {
	items []T
}

// Push adds v to the top of the stack.
func (s *Stack[T]) Push(v T) {
	// TODO: implement
}

// Pop removes and returns the top element. If the stack is empty it returns
// the zero value and false. The slot that was vacated must be reset to the
// zero value, so the stack does not keep the popped value alive.
func (s *Stack[T]) Pop() (T, bool) {
	// TODO: implement
	var zero T
	return zero, false
}

// Len returns the number of elements in the stack.
func (s *Stack[T]) Len() int {
	// TODO: implement
	return 0
}
