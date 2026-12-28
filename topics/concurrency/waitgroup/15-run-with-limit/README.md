# 15 — Run tasks with a concurrency limit

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/15-run-with-limit) · [waitgroup.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/15-run-with-limit/waitgroup.go) · [waitgroup_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/15-run-with-limit/waitgroup_test.go)

## Task

Starting a goroutine for every task can overload a server or a database. In `waitgroup.go`, implement:

- `RunWithLimit(tasks []func(), limit int)` — run the tasks concurrently, with at most `limit` of them running at the same time. Return after every task has finished. `limit` is at least `1`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/waitgroup/15-run-with-limit
```

The tests fail until you implement the function.

## Hints

- A buffered channel of size `limit` works as a semaphore. Sending to it takes a slot, and receiving from it frees one.
- Do the send in the loop, before the goroutine starts. Then the loop itself waits when all the slots are taken.
- Use a `sync.WaitGroup` to wait for the tasks, and free the slot in a `defer` inside each goroutine.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The channel's capacity is the limit. A send blocks when `limit` values are already in the channel, which means `limit` tasks are running.
- The acquire happens in the loop, not inside the goroutine. If it were inside, the loop would start every goroutine at once, and the limit would not apply.
- The release is a `defer` in the goroutine, so the slot is freed even if the task panics.
- The WaitGroup is separate from the semaphore. The semaphore limits how many run; the WaitGroup tells the caller when all of them are done.

```go
func RunWithLimit(tasks []func(), limit int) {
	sem := make(chan struct{}, limit)

	var wg sync.WaitGroup
	for _, task := range tasks {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			task()
		}()
	}
	wg.Wait()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/waitgroup/15-run-with-limit`.

</details>
