# 20 — A pipeline stage with several workers

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/20-stage-workers) · [waitgroup.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/20-stage-workers/waitgroup.go) · [waitgroup_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/20-stage-workers/waitgroup_test.go)

## Task

A pipeline stage can run several workers at once, so the work finishes faster. In `waitgroup.go`, implement:

- `Stage(in <-chan int, workers int, f func(int) int) <-chan int` — start `workers` goroutines. They all read from `in`, apply `f` to each value, and send the result to the returned channel. Close the returned channel after every worker has finished and `in` has been drained. The values may come out in any order.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/waitgroup/20-stage-workers
```

The tests fail until you implement the function.

## Hints

- Start the workers in a loop, with `Add(1)` before each `go`.
- Each worker reads with `for v := range in` and sends `f(v)` to the output.
- Close the output in a separate goroutine that calls `wg.Wait()` and then `close`. Do not close it from a worker: other workers may still send.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Several workers can read from one channel safely. Each value goes to exactly one worker, and the workers take turns.
- The output closes only after `wg.Wait()` returns, which is after every worker has finished. A worker that closed `out` would make the other workers panic on send.
- The closing goroutine is separate from the caller. `Stage` returns at once, and the caller reads the output as the workers produce values.
- This is the pattern to use for any stage with more than one worker. Exercise 16 of the channels chapter (`FanIn`) uses the same idea for several input channels.

```go
func Stage(in <-chan int, workers int, f func(int) int) <-chan int {
	out := make(chan int)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range in {
				out <- f(v)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/waitgroup/20-stage-workers`.

</details>
