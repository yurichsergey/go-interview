# 18 — A cancel function that gives a reason

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/18-cancel-with-reason) · [context.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/18-cancel-with-reason/context.go) · [context_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/18-cancel-with-reason/context_test.go)

## Task

`context.WithCancelCause` takes an `error` as the reason. Many callers have only a message. In `context.go`, implement:

- `WithCancelReason(parent context.Context) (context.Context, func(reason string))` — return a child context and a cancel function. The cancel function takes a message. After it is called, `context.Cause(ctx)` returns an error with that message.

Only the first call to the cancel function has an effect. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/context/18-cancel-with-reason
```

The tests fail until you implement the function.

## Hints

- `context.WithCancelCause(parent)` returns a context and a cancel function that takes an `error`.
- Wrap the message with `errors.New(reason)`, and call the cancel function with it.
- The child must still be cancelled when the parent is.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The function is an adapter. It keeps the `WithCancelCause` behaviour and turns a string into the `error` it needs.
- `WithCancelCause` already ignores every call after the first, so the rule "first call wins" comes for free.
- A child made from a cancelled parent gets the parent's cause, so the cancel-from-parent case works without extra code.

```go
func WithCancelReason(parent context.Context) (context.Context, func(reason string)) {
	ctx, cancel := context.WithCancelCause(parent)
	return ctx, func(reason string) {
		cancel(errors.New(reason))
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/context/18-cancel-with-reason`.

</details>
