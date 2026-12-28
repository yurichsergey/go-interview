# 18 — Run a function safely in a goroutine

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/18-go-safe-recover) · [goroutines.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/18-go-safe-recover/goroutines.go) · [goroutines_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/18-go-safe-recover/goroutines_test.go)

## Task

In `goroutines.go`, implement:

- `GoSafe(f func()) <-chan any` — run `f` in a new goroutine. The returned channel receives exactly one value when `f` ends: `nil` if `f` returned normally, or the value passed to `panic` if `f` panicked. A panic must not crash the program.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/goroutines/18-go-safe-recover
```

The tests fail until you implement the function.

## Hints

- Put a `recover()` in a `defer` inside the goroutine. It stops the panic and returns the panic value.
- `recover()` returns `nil` when nothing panicked, so you can always send its result.
- Make the channel buffered, with room for one value, so the goroutine can exit even when the caller never reads from it.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A panic in a goroutine is not caught by the goroutine that started it (see exercise 12). The `recover` has to run inside the goroutine.
- `defer func() { out <- recover() }()` runs when `f` returns or panics. `recover()` is called directly by the deferred function, so it can stop the panic. It returns `nil` when `f` returned normally, so one line covers both cases.
- The channel has a buffer of 1. If the caller never reads it, the goroutine still exits instead of leaking.

```go
func GoSafe(f func()) <-chan any {
	out := make(chan any, 1)
	go func() {
		defer func() { out <- recover() }()
		f()
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/goroutines/18-go-safe-recover`.

</details>
