# 13 — A counter that remembers its state

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/13-counter-generator) · [closures.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/13-counter-generator/closures.go) · [closures_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/13-counter-generator/closures_test.go)

## Task

In `closures.go`, implement `NewCounter(start int) func() int`. It returns a function that gives `start` on the first call, then `start + 1`, then `start + 2`, and so on.

- Each counter has its own state. Calling one counter does not change another.
- The state must be kept inside the closure, not in a package-level variable.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/closures-and-functions/13-counter-generator
```

The tests fail until you implement the function.

## Hints

- Declare `n := start` in `NewCounter`, outside the returned function. The closure keeps `n` alive between calls.
- Return the current value, then increase `n`, so the first call returns `start`.
- Two calls to `NewCounter` create two different `n` variables.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The closure captures `n`, so the value survives between calls. This is the state a closure is good at holding.
- Each call to `NewCounter` makes a new `n`, so the counters do not share state.
- The return happens before the increment, so the first call gives `start`, not `start + 1`.

```go
func NewCounter(start int) func() int {
	n := start
	return func() int {
		v := n
		n++
		return v
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/closures-and-functions/13-counter-generator`.

</details>
