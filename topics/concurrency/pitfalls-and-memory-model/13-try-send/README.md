# 13 — A send that never blocks

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/13-try-send) · [pitfalls.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/13-try-send/pitfalls.go) · [pitfalls_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/13-try-send/pitfalls_test.go)

## Task

In `pitfalls.go`, implement `TrySend(ch chan<- int, v int) bool`. It sends `v` only when the send can happen right now:

- If the channel has room, or a receiver is waiting, send and return `true`.
- Otherwise return `false` at once, and send nothing.
- A `nil` channel can never take a send, so `TrySend(nil, 1)` returns `false`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/concurrency/pitfalls-and-memory-model/13-try-send
```

The tests fail until you implement the function.

## Hints

- A `select` with a send case and a `default` case does exactly this.
- The `nil` case works without extra code, because a send on a nil channel is never ready, so `default` runs.
- Do not read from the channel inside the function. That would remove a value the caller expects.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The `select` with `default` never waits. If the send is not ready, the `default` branch runs instead.
- A `nil` channel is never ready, which is why the nil case returns `false` with no special check. Sending to `nil` without `select` would block forever.
- Use `TrySend` for data that can be dropped, such as metrics or logs, where blocking the caller would be worse than losing a value.

```go
func TrySend(ch chan<- int, v int) bool {
	select {
	case ch <- v:
		return true
	default:
		return false
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/pitfalls-and-memory-model/13-try-send`.

</details>
