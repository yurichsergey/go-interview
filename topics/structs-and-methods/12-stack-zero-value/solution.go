//go:build solution

package exercise

// Stack is a last-in, first-out stack of ints. The zero value is an empty stack.
type Stack struct {
	items []int
}

// Push adds v to the top of the stack.
func (s *Stack) Push(v int) {
	s.items = append(s.items, v)
}

// Pop removes and returns the top value. The second result is false when the
// stack is empty, and then the first result is 0.
func (s *Stack) Pop() (int, bool) {
	n := len(s.items)
	if n == 0 {
		return 0, false
	}
	v := s.items[n-1]
	s.items = s.items[:n-1]
	return v, true
}

// Len returns the number of values in the stack.
func (s Stack) Len() int {
	return len(s.items)
}
