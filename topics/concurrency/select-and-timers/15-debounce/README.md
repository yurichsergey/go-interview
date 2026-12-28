# 15 — Debounce a stream of values

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/15-debounce) · [timers.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/15-debounce/timers.go) · [timers_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/15-debounce/timers_test.go)

## Task

In `timers.go`, implement `Debounce(in <-chan int, quiet time.Duration) <-chan int`. A search box sends a value on every key press, and only the final text matters. Debounce does this for a stream:

- Remember the latest value from `in`.
- Output it only after `quiet` has passed with no new value.
- A new value before the wait ends restarts the wait.
- When `in` is closed, output the value that is still waiting, if there is one, and then close the output.

The stub returns a closed channel, so the tests fail until you implement the function. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/select-and-timers/15-debounce
```

## Hints

- Run a goroutine that loops on a `select`. One case reads `in`, the other reads a timer channel.
- Each new value starts a new timer. Keep it in a variable, so the old timer's channel is no longer read.
- A `nil` channel in a `select` never fires, so a `var fire <-chan time.Time` that is `nil` between values is an easy way to say "no timer is running".
- Close the output with `defer close(out)` so every exit path closes it.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The goroutine holds the latest value and whether one is waiting. Each arrival replaces `last` and starts a new timer, so the wait always runs from the most recent value.
- A timer that fires with no newer value sends the value and clears `fire` to `nil`, which turns that case off until the next value.
- On close, a value still waiting is sent before the function returns, so nothing is lost. The `defer` closes the output on every path.
- The old timers from earlier values fire into channels nobody reads. Go's garbage collector frees them, so they cost little. For many values per second, use one `time.Timer` and `Reset` it instead.

```go
func Debounce(in <-chan int, quiet time.Duration) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		var last int
		pending := false
		var fire <-chan time.Time
		for {
			select {
			case v, ok := <-in:
				if !ok {
					if pending {
						out <- last
					}
					return
				}
				last, pending = v, true
				fire = time.After(quiet)
			case <-fire:
				out <- last
				pending = false
				fire = nil
			}
		}
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/select-and-timers/15-debounce`.

</details>
