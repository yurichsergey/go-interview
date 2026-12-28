# 08 — Store the user in a context

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/08-user-context) · [context.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/08-user-context/context.go) · [context_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/08-user-context/context_test.go)

## Task

A web request often carries the user it belongs to. In `context.go`, implement:

- `WithUser(ctx context.Context, name string) context.Context` — return a context that carries `name`.
- `UserFrom(ctx context.Context) (string, bool)` — return the name stored in `ctx`, and `true` if there was one.

Use an **unexported key type** (for example `type userKey struct{}`) for the key. Then no other package can build the same key by accident. Do not change the signatures.

## Run the tests

```bash
go test ./topics/concurrency/context/08-user-context
```

The tests fail until you implement the functions.

## Hints

- `context.WithValue(parent, key, value)` returns a new context.
- `ctx.Value(key)` returns `any`. A type assertion `.(string)` with the two-value form tells you whether it was a string.
- A child context inherits the values of its parent, so `UserFrom` works on any context derived from the one that was set.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The key is an unexported struct type. Only this package can name `userKey{}`, so no other package's value can collide with it.
- Compare predict exercise 10: a key compares by type and value. A plain `"user"` string key would be a different key, and the test checks that.
- `UserFrom` uses the two-value type assertion, so a missing value returns `"", false` instead of panicking.

```go
type userKey struct{}

func WithUser(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, userKey{}, name)
}

func UserFrom(ctx context.Context) (string, bool) {
	name, ok := ctx.Value(userKey{}).(string)
	return name, ok
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/context/08-user-context`.

</details>
