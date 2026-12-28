# 07 — Wait for a flag

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/07-wait-flag) · [scheduler.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/07-wait-flag/scheduler.go) · [scheduler_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/07-wait-flag/scheduler_test.go)

## Task

In `scheduler.go`, implement:

- `WaitFlag(flag *atomic.Bool)` — return only after `flag` is true. Check the flag in a loop, and call `runtime.Gosched()` between checks, so that the goroutine that sets the flag can run even when there is one P.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/scheduler/07-wait-flag
```

The tests fail until you implement the function.

## Hints

- `flag.Load()` returns the current value.
- Put `runtime.Gosched()` in the loop. Without it, a spinning goroutine can keep the only P, and the setter never runs.
- Do not wait with a fixed `time.Sleep`. The loop should stop as soon as the flag is set.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The loop checks the flag and yields the P between checks, so other goroutines can run and set the flag.
- A spin loop like this is only fine for short waits. For a long wait, use a channel, a `sync.Cond`, or a WaitGroup, which park the goroutine instead of polling it.

```go
func WaitFlag(flag *atomic.Bool) {
	for !flag.Load() {
		runtime.Gosched()
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/scheduler/07-wait-flag`.

</details>
