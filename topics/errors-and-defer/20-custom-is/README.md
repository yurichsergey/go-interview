# 20 — Match errors with a custom Is method

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/20-custom-is) · [errors.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/20-custom-is/errors.go) · [errors_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/20-custom-is/errors_test.go)

## Task

`errors.Is` compares with `==` by default. An error type can change that by adding an `Is(target error) bool` method, which `errors.Is` calls. In `errors.go`, `StatusError` already has an `Error` method. Implement its `Is` method:

- `(e StatusError) Is(target error) bool` — report whether `target` matches `e`.
  - If `target` is not a `StatusError`, return `false`.
  - If the target's `Code` is `0`, it matches any `StatusError`, so return `true`.
  - Otherwise return `true` when the target's `Code` equals `e.Code`.

With this method, `errors.Is(err, StatusError{Code: 404})` matches a `404` error even though the messages differ.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/errors-and-defer/20-custom-is
```

The tests fail until you implement the method.

## Hints

- Use a type assertion with the comma-ok form, `t, ok := target.(StatusError)`, to test the type safely.
- Compare codes with `==`, and handle the zero-code wildcard with `||`.
- `errors.Is` calls your method on every error in the chain, so the wrapped `404` is checked too.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `errors.Is` first compares with `==`. When that fails, it calls an `Is` method on the error, if there is one. The method lets the type decide what "the same error" means.
- The comma-ok type assertion is safe. A target of another type gives `ok == false`, so the method returns `false` instead of panicking.
- Matching on the code, and not the message, lets callers check for a category of errors, such as any 404, without knowing the exact text.

```go
func (e StatusError) Is(target error) bool {
	t, ok := target.(StatusError)
	return ok && (t.Code == 0 || t.Code == e.Code)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/errors-and-defer/20-custom-is`.

</details>
