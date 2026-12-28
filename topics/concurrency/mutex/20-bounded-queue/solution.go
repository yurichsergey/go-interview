//go:build solution

package exercise

import "sync"

// Queue is a first-in, first-out queue of ints with a fixed capacity. Put waits
// while the queue is full, and Get waits while it is empty.
type Queue struct {
	mu       sync.Mutex
	notFull  *sync.Cond
	notEmpty *sync.Cond
	items    []int
	capacity int
}

// NewQueue returns an empty queue that holds at most capacity values. capacity
// is at least 1.
func NewQueue(capacity int) *Queue {
	q := &Queue{capacity: capacity}
	q.notFull = sync.NewCond(&q.mu)
	q.notEmpty = sync.NewCond(&q.mu)
	return q
}

// Put adds v at the back of the queue. If the queue is full, it waits until
// there is room.
func (q *Queue) Put(v int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == q.capacity {
		q.notFull.Wait()
	}
	q.items = append(q.items, v)
	q.notEmpty.Signal()
}

// Get removes and returns the value at the front of the queue. If the queue is
// empty, it waits until there is a value.
func (q *Queue) Get() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 {
		q.notEmpty.Wait()
	}
	v := q.items[0]
	q.items = q.items[1:]
	q.notFull.Signal()
	return v
}
