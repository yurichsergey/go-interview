# 18 — Find the root cause of a wrapped error

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/18-root-cause) · [errors.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/18-root-cause/errors.go) · [errors_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/18-root-cause/errors_test.go)

## Task

Errors are often wrapped several times as they travel up the call stack. Logging the root cause is often more useful than the outermost message. In `errors.go`, implement `Root(err error) error`:

- Call `errors.Unwrap` again and again while it returns a non-nil error.
- Return the last error in the chain. That is the innermost one, which wraps nothing.
- For an error that wraps nothing, return the error itself. For `nil`, return `nil`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/errors-and-defer/18-root-cause
```

The tests fail until you implement the function.

## Hints

- `errors.Unwrap(err)` returns the error that `err` wraps, or `nil` when there is none.
- A `for` loop that moves `err` down the chain, and stops when the next value is `nil`, is enough.
- `errors.Unwrap(nil)` returns `nil`, so `Root(nil)` needs no special case.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each call to `errors.Unwrap` moves one step down the chain. The loop stops when the next step is `nil`, which means the current error is the innermost one.
- `Root` returns the current error, not the next one, so an error that wraps nothing returns itself.
- This version follows a single chain of `%w`. `errors.Is` and `errors.As` also handle joined errors (from `errors.Join`), which have a list of children rather than one.

```go
func Root(err error) error {
	for {
		next := errors.Unwrap(err)
		if next == nil {
			return err
		}
		err = next
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/errors-and-defer/18-root-cause`.

</details>
