# 12 — Encode and decode JSON with struct tags

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/12-json-user-tags) · [stdlib.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/12-json-user-tags/stdlib.go) · [stdlib_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/12-json-user-tags/stdlib_test.go)

## Task

The `User` struct in `stdlib.go` has JSON tags. Implement the two functions that use them:

- `EncodeUser(u User) ([]byte, error)` — return `u` as JSON. The key names come from the tags: `name`, `email` and `age`. `email` is left out when it is empty.
- `DecodeUser(b []byte) (User, error)` — read a `User` from JSON. Return the error for broken input.

For example, `User{Name: "ann", Age: 30}` encodes as `{"name":"ann","age":30}`. Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/stdlib-io-and-http/12-json-user-tags
```

The tests fail until you implement the functions.

## Hints

- `json.Marshal` and `json.Unmarshal` do the work. The tags already say what to write.
- `Unmarshal` needs a pointer to the value it fills, so pass `&u`.
- Return the error from `Unmarshal` as it is.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The tags decide the key names and `omitempty`, so the code does not repeat them.
- `Marshal` writes the struct in the order its fields are declared, which is why the test compares the exact text.
- `Unmarshal` fills the struct through a pointer. It matches keys to fields using the tags, and it ignores keys that have no field.

```go
func EncodeUser(u User) ([]byte, error) {
	return json.Marshal(u)
}

func DecodeUser(b []byte) (User, error) {
	var u User
	err := json.Unmarshal(b, &u)
	return u, err
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/stdlib-io-and-http/12-json-user-tags`.

</details>
