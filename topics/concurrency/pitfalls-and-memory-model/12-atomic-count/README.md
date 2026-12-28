# 12 — A counter that many goroutines increment

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/12-atomic-count) · [pitfalls.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/12-atomic-count/pitfalls.go) · [pitfalls_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/12-atomic-count/pitfalls_test.go)

## Task

In `pitfalls.go`, implement `AtomicCount(n, workers int) int64`. It adds 1 to a shared counter `n` times, spread across `workers` goroutines, and returns the final count, which must be `n`.

- Use an atomic type from `sync/atomic`. A plain `int` that several goroutines increment is a data race, and the test run with `-race` catches it.
- Split the `n` increments as evenly as you can across the workers. The first `n % workers` workers each do one extra.
- A `workers` value of `0` or less counts as `1`.

Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/pitfalls-and-memory-model/12-atomic-count
```

The tests fail until you implement the function.

## Hints

- `atomic.Int64` has an `Add` method that is safe to call from many goroutines at once.
- Give each worker `n / workers` increments, and add one more to the first `n % workers` of them.
- Wait for the workers, then return `count.Load()`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Add` on an atomic value is one indivisible operation, so concurrent increments never lose an update.
- Splitting the work by `n / workers` with the remainder spread out keeps the workers balanced, and the total is exactly `n`.
- The race detector would flag a plain `count++` from several goroutines. That is the classic lost-update bug.

```go
func AtomicCount(n, workers int) int64 {
	if workers < 1 {
		workers = 1
	}
	var count atomic.Int64
	var wg sync.WaitGroup
	for w := range workers {
		share := n / workers
		if w < n%workers {
			share++
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range share {
				count.Add(1)
			}
		}()
	}
	wg.Wait()
	return count.Load()
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/pitfalls-and-memory-model/12-atomic-count`.

</details>
