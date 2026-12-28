# 17 — A Must helper that panics on error

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/17-must-helper) · [errors.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/17-must-helper/errors.go) · [errors_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/17-must-helper/errors_test.go)

## Task

Some code, such as a program's startup, cannot go on when a call fails. A `Must` helper turns the error into a panic, so the code stays short. In `errors.go`, implement the generic function:

`Must[T any](v T, err error) T`

- If `err` is `nil`, return `v`.
- If `err` is not `nil`, panic with `err` itself, not with its text. A caller can then recover it and check it with `errors.Is`.

This shape lets you write `Must(strconv.Atoi("8080"))`, because Go passes both results of one call as the two arguments.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/errors-and-defer/17-must-helper
```

The tests fail until you implement the function.

## Hints

- An `if err != nil` check, followed by `panic(err)`, is the whole function.
- Panicking with the error value keeps the type. The test recovers it as an `error` and checks it with `errors.Is`.
- Return `v` at the end, which covers the success case.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Must` is for places where an error is a programming or setup mistake. For errors a caller can handle, return the error instead.
- Panicking with `err`, not `fmt.Sprint(err)`, keeps the value an `error`. Code that recovers can still use `errors.Is` and `errors.As`.
- The standard library uses this pattern in `regexp.MustCompile` and `template.Must`.

```go
func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/errors-and-defer/17-must-helper`.

</details>
