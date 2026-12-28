# 20 — A worker pool that stops on cancel

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/20-worker-pool) · [context.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/20-worker-pool/context.go) · [context_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/20-worker-pool/context_test.go)

## Task

In `context.go`, implement:

- `WorkerPool(ctx context.Context, jobs <-chan int, workers int, f func(int) int) <-chan int` — start `workers` goroutines. Each one reads a job from `jobs`, computes `f(job)`, and sends the result to the returned channel. The pool stops when `jobs` is closed, or when `ctx` is done. Close the returned channel after every worker has exited.

Every receive from `jobs` and every send to the output must also watch `ctx`. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/context/20-worker-pool
```

The tests fail until you implement the function.

## Hints

- Each worker is a loop with a `select` on `ctx.Done()` and the receive from `jobs`.
- After a job arrives, send the result with another `select` that also watches `ctx.Done()`.
- Close the output in a separate goroutine after `wg.Wait()`, as in the `Stage` exercise in the WaitGroup chapter.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A worker can be waiting in two places: for a job, or for a reader of the output. Both waits watch `ctx.Done()`, so cancellation reaches every worker wherever it is.
- The send after `f` is its own `select`. Without it, a worker holding a result would block forever once the reader has stopped.
- The output is closed only after all workers return, so no worker can send on a closed channel. The closing goroutine is separate, so `WorkerPool` returns at once.
- A job that is taken after the cancel may still be dropped. That is the cost of stopping immediately, and it is the behaviour the spec allows.

```go
func WorkerPool(ctx context.Context, jobs <-chan int, workers int, f func(int) int) <-chan int {
	out := make(chan int)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					select {
					case out <- f(job):
					case <-ctx.Done():
						return
					}
				}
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

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/context/20-worker-pool`.

</details>
