# 14 — Close a channel without panicking

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/14-safe-close) · [pitfalls.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/14-safe-close/pitfalls.go) · [pitfalls_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/14-safe-close/pitfalls_test.go)

## Task

In `pitfalls.go`, implement `SafeClose(ch chan int) (err error)`. It closes `ch`, but it returns an error instead of crashing the program:

- A successful close returns `nil`.
- Closing an already closed channel returns an error, instead of panicking.
- Closing a `nil` channel returns an error, instead of panicking.

The result must be a named return value, so a deferred function can set it when a panic is recovered. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/concurrency/pitfalls-and-memory-model/14-safe-close
```

The tests fail until you implement the function.

## Hints

- `close` panics for a nil or already closed channel. A `defer` that calls `recover` can catch that panic.
- Set `err` inside the deferred function, which only works because `err` is a named result.
- Call `close(ch)` last, and return `nil` after it.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A `recover` in the deferred function catches the panic from a bad close. It turns the panic into the named result `err`, so the caller gets a value to check.
- The code does not check whether the channel is closed first, because Go does not offer a way to ask. Recovering is the only way to find out.
- Catching a panic like this is a last resort. The better fix is to give the close to one goroutine. Use a helper like this only where ownership is unclear, such as a shared shutdown path.

```go
func SafeClose(ch chan int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("close: %v", r)
		}
	}()
	close(ch)
	return nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/pitfalls-and-memory-model/14-safe-close`.

</details>
