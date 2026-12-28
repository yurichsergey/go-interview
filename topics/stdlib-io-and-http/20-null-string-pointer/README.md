# 20 — Turn a nullable database value into a pointer

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/20-null-string-pointer) · [stdlib.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/20-null-string-pointer/stdlib.go) · [stdlib_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/20-null-string-pointer/stdlib_test.go)

## Task

A database column can be `NULL`. The `database/sql` package reports that as a `sql.NullString`, with a `Valid` flag. Many APIs prefer a `*string`, where `nil` means no value. In `stdlib.go`, implement `NullToPtr(n sql.NullString) *string`:

- If `n.Valid` is `false`, return `nil`.
- Otherwise return a pointer to a new copy of `n.String`, so changing the value through the pointer does not change `n`.

Do not change the name or signature. No database is needed: `sql.NullString` is a plain struct.

## Run the tests

```bash
go test ./topics/stdlib-io-and-http/20-null-string-pointer
```

The tests fail until you implement the function.

## Hints

- Check `n.Valid` first. It is the flag that tells you the column had a value.
- To get a pointer to a copy, store `n.String` in a new local variable, then return its address.
- `&n.String` would point into the struct that was passed in. The function takes a copy of the struct, so that pointer would not change the caller's value, but it would tie the result to the copy. A new variable keeps things simple.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Valid` is the only reliable signal of `NULL`. An empty string with `Valid == true` is a real empty value, not a missing one.
- Copying the string into a new variable gives the pointer its own storage, so nothing else depends on it.
- This conversion comes up often when mapping database rows to API types. Many libraries offer it, but it is short enough to write yourself.

```go
func NullToPtr(n sql.NullString) *string {
	if !n.Valid {
		return nil
	}
	s := n.String
	return &s
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/stdlib-io-and-http/20-null-string-pointer`.

</details>
