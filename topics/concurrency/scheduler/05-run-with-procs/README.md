# 05 — Run with a set GOMAXPROCS

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/05-run-with-procs) · [scheduler.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/05-run-with-procs/scheduler.go) · [scheduler_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/05-run-with-procs/scheduler_test.go)

## Task

In `scheduler.go`, implement:

- `RunWithProcs(n int, f func())` — set `runtime.GOMAXPROCS` to `n`, call `f`, then put the previous value back. Restore it even if `f` panics; the panic still goes on to the caller. `n` is at least 1.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/scheduler/05-run-with-procs
```

The tests fail until you implement the function.

## Hints

- `runtime.GOMAXPROCS(n)` returns the previous value. Save it, so you can restore it without knowing the default.
- A `defer` runs on every exit, including a panic. Put the restore in a `defer`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `GOMAXPROCS` returns the old value, so the function can restore it without knowing what the default was.
- The `defer` runs whether `f` returns or panics. Without it, a panicking `f` would leave the process with the wrong setting for the rest of the program.

```go
func RunWithProcs(n int, f func()) {
	prev := runtime.GOMAXPROCS(n)
	defer runtime.GOMAXPROCS(prev)
	f()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/scheduler/05-run-with-procs`.

</details>
