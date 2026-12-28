# 13 — Run a function on each tick

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/13-run-ticks) · [timers.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/13-run-ticks/timers.go) · [timers_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/13-run-ticks/timers_test.go)

## Task

In `timers.go`, implement `RunTicks(d time.Duration, n int, f func(int))`. It calls `f(0)`, then `f(1)`, up to `f(n-1)`, with one call per tick of a ticker that fires every `d`.

- Stop the ticker before the function returns, so it does not keep running.
- For `n` of `0` or less, return without calling `f` and without starting a ticker.

Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/select-and-timers/13-run-ticks
```

The tests fail until you implement the function.

## Hints

- `time.NewTicker(d)` gives a ticker. Its `C` channel receives one value per tick.
- Wait for `<-t.C` before each call to `f`, so the calls happen on the ticks.
- `defer t.Stop()` cleans up the ticker however the function exits.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each iteration waits for the next tick, then calls `f`. The loop runs `n` times, so exactly `n` calls are made.
- `defer t.Stop()` runs even when `f` panics, so the ticker is never left running.
- The early return for `n <= 0` happens before the ticker is created, so there is nothing to clean up.

```go
func RunTicks(d time.Duration, n int, f func(int)) {
	if n <= 0 {
		return
	}
	t := time.NewTicker(d)
	defer t.Stop()
	for i := range n {
		<-t.C
		f(i)
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/select-and-timers/13-run-ticks`.

</details>
