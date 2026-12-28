# 20 — Chain middleware around a handler

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/20-middleware-chain) · [closures.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/20-middleware-chain/closures.go) · [closures_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/20-middleware-chain/closures_test.go)

## Task

A middleware takes a handler and returns a new handler that does extra work around it. In `closures.go`, `Handler` and `Middleware` are already declared. Implement `Chain(h Handler, mws ...Middleware) Handler`:

- Wrap `h` with each middleware in `mws`.
- The first middleware is the outermost. With `Chain(h, m1, m2)`, a call runs `m1` first, then `m2`, then `h`, and the results come back out in the reverse order.
- With no middleware, return `h` itself.

The test wraps the text in brackets and braces, so the order is visible in the output. Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/closures-and-functions/20-middleware-chain
```

The tests fail until you implement the function.

## Hints

- Wrap from the inside out. The innermost middleware is the last one in `mws`, so start there.
- Loop from `len(mws) - 1` down to `0`. Each step sets `h = mws[i](h)`.
- After the loop, `h` is the outermost handler, which is the one to return.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each middleware wraps the handler it receives. To make the first one the outermost, the wrapping must start with the last one.
- Working backwards, the final `h` is `m1(m2(h))`, so a call to it goes through `m1` first.
- A chain of middleware is how web frameworks build request pipelines, such as logging, then authentication, then the handler. The same idea is in exercise 17 of the interfaces topic.

```go
func Chain(h Handler, mws ...Middleware) Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/closures-and-functions/20-middleware-chain`.

</details>
