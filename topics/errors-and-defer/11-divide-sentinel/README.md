# 11 — A sentinel error for division by zero

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/11-divide-sentinel) · [errors.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/11-divide-sentinel/errors.go) · [errors_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/11-divide-sentinel/errors_test.go)

## Task

Go has no exceptions. Functions return an error, and a sentinel error is a package-level value that callers compare against. In `errors.go`, implement:

- `Divide(a, b int) (int, error)` — return `a / b` and `nil`. If `b` is `0`, return `0` and `ErrDivideByZero`.

`ErrDivideByZero` is already declared. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/errors-and-defer/11-divide-sentinel
```

The tests fail until you implement the function.

## Hints

- Check `b == 0` before you divide. Dividing an integer by zero panics, so the check must come first.
- Return the sentinel value itself, not a new error with the same text. Callers compare with `errors.Is`, and that only works with the same value.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Integer division by zero panics in Go, so the check is required. A function that can fail should return an error instead of panicking.
- The sentinel is one shared value. Callers test for it with `errors.Is(err, ErrDivideByZero)`, and that check works even when the error is wrapped later.
- The zero value (`0`) is returned with the error. The caller should look at the error first.

```go
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/errors-and-defer/11-divide-sentinel`.

</details>
