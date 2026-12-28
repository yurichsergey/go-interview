# 07 — Count values until cancelled

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/07-count-until-done) · [context.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/07-count-until-done/context.go) · [context_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/07-count-until-done/context_test.go)

## Task

In `context.go`, implement:

- `CountUntilDone(ctx context.Context, in <-chan int) int` — read values from `in` and count them. Stop when `in` is closed, or when `ctx` is done. Return the count.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/context/07-count-until-done
```

The tests fail until you implement the function.

## Hints

- Loop with a `select` that has two cases: `ctx.Done()`, and the receive from `in`.
- In the receive case, use the two-value form `v, ok := <-in` to see whether the channel is closed.
- Count only the values that were actually received.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The loop waits on two things at once: more input, or cancellation. Whichever happens first decides the next step.
- A closed `in` ends the count normally. A cancelled context ends it early, and the count is the number received so far.
- This is the standard shape for a consumer that must honour cancellation, the same `select` pattern as predict exercise 13.

```go
func CountUntilDone(ctx context.Context, in <-chan int) int {
	n := 0
	for {
		select {
		case <-ctx.Done():
			return n
		case _, ok := <-in:
			if !ok {
				return n
			}
			n++
		}
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/context/07-count-until-done`.

</details>
