# 12 — Wrap errors with context

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/12-wrap-port-parse) · [errors.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/12-wrap-port-parse/errors.go) · [errors_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/12-wrap-port-parse/errors_test.go)

## Task

A caller of `ParsePort` should know what went wrong and why. In `errors.go`, implement `ParsePort(s string) (int, error)`:

1. Convert `s` to an `int` with `strconv.Atoi`. If that fails, return `0` and an error that wraps the `strconv` error with `%w`, with the message `parse port "<s>": <original error>`.
2. If the number is less than `1` or greater than `65535`, return `0` and an error that wraps `ErrPortRange` with `%w`, with the message `port <n>: port out of range`.
3. Otherwise return the number and `nil`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/errors-and-defer/12-wrap-port-parse
```

The tests fail until you implement the function.

## Hints

- `strconv.Atoi` already returns an error that wraps `strconv.ErrSyntax`. Your job is to add context without losing that link.
- Use `fmt.Errorf` with `%w`, not `%v`. Only `%w` keeps the chain, so `errors.Is` still works.
- Check the range after a successful parse.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `%w` adds context to an error and keeps the original inside it. Callers can add more context up the stack, and they can still check the root cause with `errors.Is`.
- `%v` would make the message but break the chain. `errors.Is(err, strconv.ErrSyntax)` would then be `false`.
- Two different causes (bad syntax, out of range) each get their own wrapped error, so callers can tell them apart.

```go
func ParsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse port %q: %w", s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port %d: %w", n, ErrPortRange)
	}
	return n, nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/errors-and-defer/12-wrap-port-parse`.

</details>
