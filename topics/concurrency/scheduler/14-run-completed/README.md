# 14 — Run a function and report if it finished

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/14-run-completed) · [scheduler.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/14-run-completed/scheduler.go) · [scheduler_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/14-run-completed/scheduler_test.go)

## Task

In `scheduler.go`, implement:

- `RunCompleted(f func()) bool` — run `f` in a new goroutine and wait for it. Return `true` if `f` returned normally, and `false` if `f` called `runtime.Goexit`. Deferred calls in `f` must still run in both cases. If `f` panics, the panic is not recovered.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/scheduler/14-run-completed
```

The tests fail until you implement the function.

## Hints

- Start a goroutine that sets a local `ok := false`, calls `f`, and then sets `ok = true`.
- Put the send on a channel in a `defer`, so it runs even after `runtime.Goexit`. The deferred send reports `ok`.
- The caller receives from the channel and returns the value.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `runtime.Goexit` runs the deferred calls and then ends the goroutine, without going through the code after the call. So `ok` is still `false` when the deferred send runs.
- A normal return reaches `ok = true` before the deferred send, so the caller gets `true`.
- A defer is the only way to report in both cases. A plain send at the end of the goroutine would never run after `Goexit`, and `RunCompleted` would wait forever.

```go
func RunCompleted(f func()) bool {
	completed := make(chan bool)
	go func() {
		ok := false
		defer func() { completed <- ok }()
		f()
		ok = true
	}()
	return <-completed
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/scheduler/14-run-completed`.

</details>
