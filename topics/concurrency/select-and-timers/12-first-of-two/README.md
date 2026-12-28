# 12 — Take whichever channel is ready first

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/12-first-of-two) · [timers.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/12-first-of-two/timers.go) · [timers_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/12-first-of-two/timers_test.go)

## Task

In `timers.go`, implement `FirstOfTwo(a, b <-chan string) string`. It returns the first value that arrives on either channel. If nothing arrives, it waits.

The test cases are built so that only one channel ever sends, so the answer is always the same. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/select-and-timers/12-first-of-two
```

The tests fail until you implement the function.

## Hints

- A `select` with one receive case per channel waits for the first one that is ready.
- Return the value from the case that fires.
- Do not loop: one `select` is enough.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `select` takes whichever receive is ready first. If both are ready at once, it picks one at random, which is why the tests give only one sender.
- Each case returns its value, so the function never waits longer than the first arrival.
- This pattern is the basis of fan-in: a `select` over several sources, rather than a loop that reads each one in turn.

```go
func FirstOfTwo(a, b <-chan string) string {
	select {
	case s := <-a:
		return s
	case s := <-b:
		return s
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/select-and-timers/12-first-of-two`.

</details>
