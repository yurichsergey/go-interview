# 16 — Run every task at once

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/16-run-all-tasks) · [scheduler.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/16-run-all-tasks/scheduler.go) · [scheduler_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/16-run-all-tasks/scheduler_test.go)

## Task

In `scheduler.go`, implement:

- `RunAll(n int, f func(i int))` — call `f(0)`, `f(1)`, … `f(n-1)`, each in its own goroutine, and return after all of them have returned. Tasks may block (for example, on a channel), so `RunAll` must not limit how many of them run at once. That means it cannot use a fixed pool of `runtime.GOMAXPROCS(0)` workers.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/scheduler/16-run-all-tasks
```

The tests fail until you implement the function.

## Hints

- One goroutine per task is enough. A `sync.WaitGroup` waits for all of them.
- Go 1.22 gives each loop iteration its own `i`, so the closure can use it directly.
- Write down why a worker pool sized by `GOMAXPROCS` would fail the barrier test before you write the code.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `GOMAXPROCS` limits how many goroutines run Go code at the same time, not how many goroutines exist. A task that blocks gives up its P, so a waiting task does not stop the others.
- The barrier test makes every task wait until all `n` tasks have started. A pool of `GOMAXPROCS(1)` workers would have only one task running, which would never finish. So this design fails the test, and the one-goroutine-per-task design passes.
- This is why I/O-bound work often needs more goroutines than CPUs. A limit should match the resource that is really scarce, such as connections, not the number of CPUs.

```go
func RunAll(n int, f func(i int)) {
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f(i)
		}()
	}
	wg.Wait()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/scheduler/16-run-all-tasks`.

</details>
