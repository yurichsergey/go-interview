# 11 — A worker pool that keeps the input order

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/11-worker-pool-ordered) · [patterns.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/11-worker-pool-ordered/patterns.go) · [patterns_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/11-worker-pool-ordered/patterns_test.go)

## Task

In `patterns.go`, implement `WorkerPool(jobs []int, workers int, f func(int) int) []int`. It applies `f` to every job, using `workers` goroutines at once.

- The result for `jobs[i]` goes at index `i` of the returned slice, so the order matches the input, even though the jobs finish in any order.
- A `workers` value of `0` or less counts as `1`.
- For no jobs, return an empty slice.

Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/patterns/11-worker-pool-ordered
```

The tests fail until you implement the function.

## Hints

- Create the result slice with `make([]int, len(jobs))`. Each worker writes to its own index, so the workers never write the same element.
- Send indexes, not values, on the channel. A worker reads `jobs[i]` and writes `results[i]`.
- Close the index channel after you send every index, then wait for the workers.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Sending indexes lets each worker know where its result belongs. The order of completion no longer matters.
- Each index is handled by exactly one worker, so no two goroutines write the same element. That is why the slice needs no mutex.
- `wg.Wait` makes every worker's writes visible before the function returns, which is what the race detector checks.

```go
func WorkerPool(jobs []int, workers int, f func(int) int) []int {
	if workers < 1 {
		workers = 1
	}
	results := make([]int, len(jobs))
	idx := make(chan int)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range idx {
				results[i] = f(jobs[i])
			}
		}()
	}

	for i := range jobs {
		idx <- i
	}
	close(idx)
	wg.Wait()
	return results
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/patterns/11-worker-pool-ordered`.

</details>
