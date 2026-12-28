# 13 — Find a typed error with errors.As

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/13-validate-as) · [errors.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/13-validate-as/errors.go) · [errors_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/13-validate-as/errors_test.go)

## Task

A sentinel error says only that something went wrong. A typed error can carry details, such as which field failed. In `errors.go`, implement:

- `(e *ValidationError) Error() string` — return `invalid <field>: <reason>`, for example `invalid age: out of range`.
- `Validate(name string, age int) error` — check the name and age:
  - an empty `name` gives `&ValidationError{Field: "name", Reason: "required"}`;
  - an `age` below `0` or above `150` gives `&ValidationError{Field: "age", Reason: "out of range"}`;
  - otherwise return `nil`.

When both are wrong, report the name first. Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/errors-and-defer/13-validate-as
```

The tests fail until you implement the functions.

## Hints

- Return a pointer, `&ValidationError{...}`, because the method is on `*ValidationError`. A caller finds it with `var ve *ValidationError` and `errors.As(err, &ve)`.
- `errors.As` needs the target type to match exactly. A `ValidationError` value would not match a `*ValidationError` target.
- Check the name before the age, so the name error comes first.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `errors.As` looks for an error in the chain whose type matches the target. A caller that needs `Field` can get the whole struct, not only the message.
- The method has a pointer receiver and `Validate` returns a pointer. Both use the same type, so `errors.As` matches.
- Sentinel errors answer "what kind of failure?". Typed errors answer "what failure, with what details?". Use whichever gives callers the information they need.

```go
func (e *ValidationError) Error() string {
	return "invalid " + e.Field + ": " + e.Reason
}

func Validate(name string, age int) error {
	if name == "" {
		return &ValidationError{Field: "name", Reason: "required"}
	}
	if age < 0 || age > 150 {
		return &ValidationError{Field: "age", Reason: "out of range"}
	}
	return nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/errors-and-defer/13-validate-as`.

</details>
