//go:build !solution

package exercise

// Queue is a first-in, first-out queue of values of type T. The zero value is an
// empty queue, ready to use.
type Queue[T any] struct {
	items []T
}

// Enqueue adds v at the back of the queue.
func (q *Queue[T]) Enqueue(v T) {
	// TODO: implement
}

// Dequeue removes and returns the value at the front of the queue. The second
// result is false when the queue is empty, and then the first result is the zero
// value of T.
func (q *Queue[T]) Dequeue() (T, bool) {
	// TODO: implement
	var zero T
	return zero, false
}

// Len returns the number of values in the queue.
func (q Queue[T]) Len() int {
	// TODO: implement
	return 0
}
