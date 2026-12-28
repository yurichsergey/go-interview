//go:build !solution

package exercise

// Queue is a first-in, first-out queue of ints with a fixed capacity. Put waits
// while the queue is full, and Get waits while it is empty.
type Queue struct{}

// NewQueue returns an empty queue that holds at most capacity values. capacity
// is at least 1.
func NewQueue(capacity int) *Queue {
	// TODO: implement
	return &Queue{}
}

// Put adds v at the back of the queue. If the queue is full, it waits until
// there is room.
func (q *Queue) Put(v int) {
	// TODO: implement
}

// Get removes and returns the value at the front of the queue. If the queue is
// empty, it waits until there is a value.
func (q *Queue) Get() int {
	// TODO: implement
	return 0
}
