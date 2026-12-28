//go:build !solution

package exercise

// Stack is a last-in, first-out stack of ints. The zero value is an empty stack.
type Stack struct {
	items []int
}

// Push adds v to the top of the stack.
func (s *Stack) Push(v int) {
	// TODO: implement
}

// Pop removes and returns the top value. The second result is false when the
// stack is empty, and then the first result is 0.
func (s *Stack) Pop() (int, bool) {
	// TODO: implement
	return 0, false
}

// Len returns the number of values in the stack.
func (s Stack) Len() int {
	// TODO: implement
	return 0
}
