# 18 — Limit how many goroutines run at once

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/18-bounded-parallel-for) · [pitfalls.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/18-bounded-parallel-for/pitfalls.go) · [pitfalls_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/18-bounded-parallel-for/pitfalls_test.go)

## Task

In `pitfalls.go`, implement `BoundedParallel(items []int, limit int, f func(int))`. It calls `f` for every item, with no more than `limit` calls running at once:

- Every item is passed to `f` exactly once.
- At most `limit` calls run at the same time. The test records the peak and checks it.
- The function returns only after every call has finished.
- A `limit` of `0` or less counts as `1`.

Start the goroutines in the loop, but make the loop wait for a free slot before it starts each one. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/pitfalls-and-memory-model/18-bounded-parallel-for
```

The tests fail until you implement the function.

## Hints

- A buffered channel of size `limit` works as a semaphore. Send before each goroutine starts, and receive when it finishes.
- Because the send is in the loop, the loop itself pauses when the limit is reached.
- The `WaitGroup` makes the function wait for the last goroutines, not only the ones the loop started.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The send into `sem` blocks when `limit` calls are running, so the loop never starts more than that many goroutines.
- Each goroutine releases its slot in a `defer`, so the slot comes back even if `f` panics.
- Starting one goroutine per item with no limit is simpler, but a million items would start a million goroutines at once. The limit keeps the memory use flat.

```go
func BoundedParallel(items []int, limit int, f func(int)) {
	if limit < 1 {
		limit = 1
	}
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for _, item := range items {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() {
				<-sem
				wg.Done()
			}()
			f(item)
		}()
	}
	wg.Wait()
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/pitfalls-and-memory-model/18-bounded-parallel-for`.

</details>
