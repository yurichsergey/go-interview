//go:build solution

package exercise

// Queue is a first-in, first-out queue of values of type T. The zero value is an
// empty queue, ready to use.
type Queue[T any] struct {
	items []T
}

// Enqueue adds v at the back of the queue.
func (q *Queue[T]) Enqueue(v T) {
	q.items = append(q.items, v)
}

// Dequeue removes and returns the value at the front of the queue. The second
// result is false when the queue is empty, and then the first result is the zero
// value of T.
func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}
	v := q.items[0]
	q.items = q.items[1:]
	return v, true
}

// Len returns the number of values in the queue.
func (q Queue[T]) Len() int {
	return len(q.items)
}
