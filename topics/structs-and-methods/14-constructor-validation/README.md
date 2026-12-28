# 14 — A constructor that validates

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/14-constructor-validation) · [structs.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/14-constructor-validation/structs.go) · [structs_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/14-constructor-validation/structs_test.go)

## Task

In `structs.go`, implement `NewUser(name, email string) (*User, error)`. It is the only way the code should create a `User`, so it checks the input first.

1. Trim the spaces from both `name` and `email`.
2. If the name is empty, return `ErrEmptyName`.
3. The email must contain an `@` with at least one character before it and at least one after it. Otherwise return `ErrBadEmail`.
4. Otherwise return a pointer to a `User` with the trimmed values and a `nil` error.

When it returns an error, the user must be `nil`. Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/structs-and-methods/14-constructor-validation
```

The tests fail until you implement the function.

## Hints

- `strings.TrimSpace` removes spaces from both ends.
- `strings.Index(email, "@")` returns the position of the `@`, or `-1` when there is none.
- Return `&User{...}` for a valid user. A constructor that returns a pointer lets callers tell "no user" from "empty user" by checking `nil`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Validation lives in the constructor, so every `User` that exists is valid. Code that receives a `*User` does not repeat the checks.
- The sentinel errors can be compared with `errors.Is`, so callers can react to each case.
- The `at <= 0` check covers a missing `@` (where `Index` is `-1`) and an `@` at the start. The `at == len(email)-1` check covers an `@` at the end.

```go
func NewUser(name, email string) (*User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if name == "" {
		return nil, ErrEmptyName
	}
	at := strings.Index(email, "@")
	if at <= 0 || at == len(email)-1 {
		return nil, ErrBadEmail
	}
	return &User{Name: name, Email: email}, nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/structs-and-methods/14-constructor-validation`.

</details>
