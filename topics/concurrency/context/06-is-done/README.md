# 06 — Check for cancellation without waiting

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/06-is-done) · [context.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/06-is-done/context.go) · [context_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/06-is-done/context_test.go)

## Task

In `context.go`, implement:

- `IsDone(ctx context.Context) bool` — return `true` if `ctx` is already done (cancelled, or its deadline has passed), and `false` otherwise. It must not wait.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/context/06-is-done
```

The tests fail until you implement the function.

## Hints

- `ctx.Done()` is a channel that is closed when the context is done.
- A receive on a closed channel is ready at once. A receive on an open channel is not.
- A `select` with a `default` case does not block.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- In a `select` with `default`, the `Done` case is taken only if the channel is already closed. Otherwise `default` runs, so the check never waits.
- The same check works for a deadline, because a context with a deadline closes its `Done` channel when the deadline passes.
- Checking `ctx.Err() != nil` gives the same answer. The `select` form is the idiom that is easiest to recognise when reading code that uses channels.

```go
func IsDone(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return true
	default:
		return false
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/context/06-is-done`.

</details>
