# 16 — A generic FIFO queue

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/16-queue) · [generics.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/16-queue/generics.go) · [generics_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/16-queue/generics_test.go)

## Task

A queue returns values in the order they were added. In `generics.go`, implement a generic `Queue[T any]`. `var q Queue[string]` must be a working empty queue, so you do not need a constructor.

- `(q *Queue[T]) Enqueue(v T)` — add `v` at the back.
- `(q *Queue[T]) Dequeue() (T, bool)` — remove and return the front value. When the queue is empty, return the zero value of `T` and `false`.
- `(q Queue[T]) Len() int` — return the number of values.

Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/generics/16-queue
```

The tests fail until you implement the methods.

## Hints

- A slice works well. `append` adds at the back, and `items[1:]` removes the front.
- Check for an empty queue before you read the front, so `Dequeue` never indexes an empty slice.
- `var zero T` gives the empty result for any `T`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Enqueue appends and dequeue takes the first element, so the first value in is the first out.
- Reslicing with `items[1:]` removes the front without copying. The slice gives up memory at the front only when it is reallocated later, which is fine for an exercise.
- `Enqueue` and `Dequeue` change the queue, so they take a pointer receiver. `Len` only reads, so it takes a value receiver, the same as in the structs topic.

```go
func (q *Queue[T]) Enqueue(v T) {
	q.items = append(q.items, v)
}

func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}
	v := q.items[0]
	q.items = q.items[1:]
	return v, true
}

func (q Queue[T]) Len() int {
	return len(q.items)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/generics/16-queue`.

</details>
