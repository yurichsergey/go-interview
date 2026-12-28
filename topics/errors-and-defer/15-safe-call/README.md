# 15 — Turn a panic into an error

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/15-safe-call) · [errors.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/15-safe-call/errors.go) · [errors_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/15-safe-call/errors_test.go)

## Task

A library that calls user code should not crash the whole program when that code panics. In `errors.go`, implement `SafeCall(f func()) (err error)`:

- Run `f`.
- If `f` returns normally, return `nil`.
- If `f` panics, recover the panic and return an error whose message is `panic: ` followed by the panic value. For example, `panic("boom")` gives `panic: boom`, and `panic(42)` gives `panic: 42`.

The result must be a named return value, so the deferred function can set it. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/errors-and-defer/15-safe-call
```

The tests fail until you implement the function.

## Hints

- `defer` a function that calls `recover()`. `recover` returns `nil` when nothing panicked.
- Assign to `err` in the deferred function. That only works because `err` is a named result.
- Call `f()` as the last step before `return nil`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A deferred function runs even when the function panics. It calls `recover`, which stops the panic and returns its value.
- The panic value is `any`, so `%v` formats it, whether it is a string, an int or an error.
- The named result `err` is set inside the deferred function. That is the only way to change the return value after a panic, because the function never reaches its own `return`.
- Recover only at boundaries, such as a request handler or a worker. Recovering everywhere hides bugs.

```go
func SafeCall(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	f()
	return nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/errors-and-defer/15-safe-call`.

</details>
