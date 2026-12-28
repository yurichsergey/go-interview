# 20 — A bounded queue

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/20-bounded-queue) · [mutex.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/20-bounded-queue/mutex.go) · [mutex_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/20-bounded-queue/mutex_test.go)

## Task

In `mutex.go`, implement a first-in, first-out queue of ints with a fixed capacity. `Put` waits while the queue is full, and `Get` waits while it is empty.

- `NewQueue(capacity int) *Queue` — return an empty queue that holds at most `capacity` values. `capacity` is at least 1.
- `(q *Queue) Put(v int)` — add `v` at the back. If the queue is full, wait until there is room.
- `(q *Queue) Get() int` — remove and return the value at the front. If the queue is empty, wait until there is a value.

Use one `sync.Mutex` for the state, and two `sync.Cond` values that share it: `notFull` for `Put` and `notEmpty` for `Get`. Each waiter must check its condition in a `for` loop. After a change, signal the other side.

Do not change the signatures.

## Run the tests

```bash
go test ./topics/concurrency/mutex/20-bounded-queue
```

The tests fail until you implement the methods. Check your code with the race detector too: `go test -race`.

## Hints

- `sync.NewCond(&q.mu)` makes a condition that uses the queue's mutex. Make two of them.
- In `Put`: lock, loop while `len(items) == capacity` and call `notFull.Wait()`, append, then `notEmpty.Signal()`.
- In `Get`: lock, loop while `len(items) == 0` and call `notEmpty.Wait()`, take the first item, then `notFull.Signal()`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Wait` unlocks the mutex while the goroutine sleeps, and locks it again before it returns. So the checks and the changes always happen under the lock.
- Two conditions let a `Put` wake only a `Get`, and a `Get` wake only a `Put`. With one condition for both, a `Signal` could wake a goroutine of the same kind, and it would wait again for nothing.
- The `for` loops re-check the state after every wake-up. Another goroutine may have taken the room or the value first.
- `Signal` is enough here: each change makes exactly one waiter able to proceed. Use `Broadcast` when several waiters might be able to proceed.

```go
type Queue struct {
	mu       sync.Mutex
	notFull  *sync.Cond
	notEmpty *sync.Cond
	items    []int
	capacity int
}

func NewQueue(capacity int) *Queue {
	q := &Queue{capacity: capacity}
	q.notFull = sync.NewCond(&q.mu)
	q.notEmpty = sync.NewCond(&q.mu)
	return q
}

func (q *Queue) Put(v int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == q.capacity {
		q.notFull.Wait()
	}
	q.items = append(q.items, v)
	q.notEmpty.Signal()
}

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
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/mutex/20-bounded-queue`.

</details>
