# 17 — Handler middleware

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/17-handler-middleware) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/17-handler-middleware/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/17-handler-middleware/interfaces_test.go)

## Task

This exercise uses the middleware pattern from `net/http`. A `Handler` takes a request and returns a response. A `Middleware` takes a handler and returns a new handler that does something extra before or after calling it. In `interfaces.go`, implement:

- `HandlerFunc.Handle(req string) string` — call the function. This lets a plain `func` be used as a `Handler`.
- `Chain(h Handler, mws ...Middleware) Handler` — wrap `h` with each middleware. The first middleware is the outermost one: it runs first when a request comes in and last when the response goes out.

With no middlewares, `Chain` returns `h` unchanged. Do not change the signatures.

## Run the tests

```bash
go test ./topics/interfaces/17-handler-middleware
```

The tests fail until you implement the methods.

## Hints

- `HandlerFunc` is a function type, so inside `Handle` the receiver `f` can be called directly.
- To get the order right, wrap in reverse: the last middleware wraps `h` first, and the first middleware wraps everything last.
- `Middleware` is a function type, so `mws[i](h)` is a call.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `HandlerFunc` is the adapter that lets a function satisfy an interface. The same idea is used by `http.HandlerFunc`. Any type with a method can satisfy an interface, including a function type.
- A middleware is a function from `Handler` to `Handler`, so a chain is just nested calls. Wrapping in reverse order means the first middleware is the outermost.
- `Chain` does not need to know what the middlewares do. Each one is only a value that satisfies the `Middleware` type.

```go
func (f HandlerFunc) Handle(req string) string {
	return f(req)
}

func Chain(h Handler, mws ...Middleware) Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/17-handler-middleware`.

</details>
