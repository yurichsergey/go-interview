# 19 — Describe an error with errors.As

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/19-errors-as-describe) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/19-errors-as-describe/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/19-errors-as-describe/interfaces_test.go)

## Task

Errors are often wrapped with `fmt.Errorf("...: %w", err)`. A type switch on the error sees only the outer error, so it does not find the inner one. `errors.As` searches the whole chain. In `interfaces.go`, implement:

- `Describe(err error) string`:
  - `nil` gives `"nil"`.
  - A `*NotFoundError` gives `"missing "` followed by its `Resource`. This must also work when the error is wrapped one or more times.
  - Any other error gives `"other: "` followed by `err.Error()`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/interfaces/19-errors-as-describe
```

The tests fail until you implement the function.

## Hints

- Check for `nil` first. `errors.As` with a `nil` error returns `false`, so the `nil` case still needs its own branch.
- Declare `var nf *NotFoundError` and pass `&nf` to `errors.As`. The second argument must be a pointer to a variable of the target type.
- Calling `err.Error()` on a wrapped error includes the wrapping text, which the test expects.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `errors.As` walks the chain of wrapped errors with `Unwrap`. It stops at the first error that can be assigned to `*NotFoundError` and stores it in `nf`.
- This is the interface-based part of errors in Go. `errors.As` checks assignability at run time, so it works with any target type.
- A type switch or a direct assertion `err.(*NotFoundError)` would miss a wrapped error.

```go
func Describe(err error) string {
	if err == nil {
		return "nil"
	}
	var nf *NotFoundError
	if errors.As(err, &nf) {
		return "missing " + nf.Resource
	}
	return "other: " + err.Error()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/19-errors-as-describe`.

</details>
