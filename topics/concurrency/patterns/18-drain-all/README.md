# 18 — Drain a channel with a fixed number of workers

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/18-drain-all) · [patterns.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/18-drain-all/patterns.go) · [patterns_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/18-drain-all/patterns_test.go)

## Task

In `patterns.go`, implement `DrainAll(in <-chan int, workers int, f func(int))`. It calls `f` for every value from `in`, using `workers` goroutines at once:

- Each value is passed to `f` exactly once.
- The function returns only after `in` is closed and every call to `f` has finished. Values still in the channel are not lost.
- A `workers` value of `0` or less counts as `1`.

Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/patterns/18-drain-all
```

The tests fail until you implement the function.

## Hints

- Start `workers` goroutines. Each one ranges over `in`, so the channel gives each value to one worker.
- A `sync.WaitGroup` tracks the workers. Wait for them before returning.
- The loop ends when `in` is closed and empty, so the function needs no other stop signal.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each worker ranges over the same channel. A receive gives a value to exactly one worker, so no value is handled twice.
- The loop exits when `in` is closed and empty. Values already queued are processed first, which makes the shutdown graceful.
- `wg.Wait` returns only when all workers have exited, so every `f` call has finished by the time the caller continues.
- The worker count limits how many values are handled at once, which is the point of a pool.

```go
func DrainAll(in <-chan int, workers int, f func(int)) {
	if workers < 1 {
		workers = 1
	}
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range in {
				f(v)
			}
		}()
	}
	wg.Wait()
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/patterns/18-drain-all`.

</details>
