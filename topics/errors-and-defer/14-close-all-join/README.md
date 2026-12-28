# 14 — Close everything and join the errors

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/14-close-all-join) · [errors.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/14-close-all-join/errors.go) · [errors_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/14-close-all-join/errors_test.go)

## Task

When a function has several resources to close, stopping at the first error leaves the rest open. In `errors.go`, implement `CloseAll(cs ...io.Closer) error`:

- Call `Close` on every closer, in order, even when an earlier one returns an error.
- Collect every non-nil error and return them with `errors.Join`.
- If all closes succeed, return `nil`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/errors-and-defer/14-close-all-join
```

The tests fail until you implement the function.

## Hints

- A loop over `cs` that does not `return` on the first error does what the task asks.
- `errors.Join` skips `nil` arguments, so you can call it on a collected slice, even an empty one.
- `errors.Join(errs...)` with no non-nil errors returns `nil`, so you do not need a separate check.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The loop does not stop on an error. Each resource gets closed, which matters when the caller will not close them again.
- `errors.Join` gives one error that `errors.Is` can search for each cause, so the caller can see every failure.
- Returning `nil` when nothing failed follows from `Join` itself, which returns `nil` for an empty list.

```go
func CloseAll(cs ...io.Closer) error {
	var errs []error
	for _, c := range cs {
		if err := c.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/errors-and-defer/14-close-all-join`.

</details>
