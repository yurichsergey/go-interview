# 10 — Return an untyped nil

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/10-return-untyped-nil) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/10-return-untyped-nil/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/10-return-untyped-nil/interfaces_test.go)

## Task

`ValidationError` is a struct with a pointer-receiver `Error` method. In `interfaces.go`, implement:

- `Validate(age int) error` — return `&ValidationError{Field: "age"}` when `age` is negative, and `nil` otherwise.

The valid case must return a `nil` `error`, not a `nil` `*ValidationError` stored in an `error`. See exercise 09 for why that difference matters.

Do not change the signature.

## Run the tests

```bash
go test ./topics/interfaces/10-return-untyped-nil
```

The tests fail until you implement the function.

## Hints

- Write the function so the `return nil` is the literal `nil` for the `error` result. Do not declare a `var verr *ValidationError` and return it.
- `errors.As` finds the `*ValidationError` in the error chain, so the test can check the type.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The usual bug is to declare `var verr *ValidationError`, set it when the input is invalid, and `return verr` at the end. A nil `*ValidationError` turned into an `error` is not `nil`, so every caller sees an error.
- Returning the literal `nil` works because an untyped `nil` gives an interface with no type and no value.
- Rule of thumb: when a function returns `error`, return a value of a concrete error type only when there is an error.

```go
func Validate(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age"}
	}
	return nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/10-return-untyped-nil`.

</details>
