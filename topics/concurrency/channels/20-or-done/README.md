# 20 — Or-done: stop on a done signal

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/20-or-done) · [channels.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/20-or-done/channels.go) · [channels_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/20-or-done/channels_test.go)

## Task

In `channels.go`, implement:

- `OrDone(done <-chan struct{}, in <-chan int) <-chan int` — forward values from `in` to the returned channel. Stop when `in` is closed, or when `done` is closed. Then close the returned channel.

The forwarding must never block forever. If `done` is closed while a value is waiting to be sent, drop that value and exit. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/channels/20-or-done
```

The tests fail until you implement the function.

## Hints

- A `select` in a loop can wait for `done` and for the next value from `in` at the same time.
- Sending the value is also a `select`, with `done` as the second case. Without it, a goroutine blocked on `out <- v` would stay stuck if nobody reads `out` any more.
- `defer close(out)` closes the output on every return path.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The goroutine has two places where it can wait: for the next input, and for a reader to take the output. Each place needs a `done` case, or a cancelled pipeline would leave goroutines blocked forever.
- The inner `select` covers the case where `done` closes while a value is ready to send. Without it, the goroutine would block on `out <- v` for a reader that has already left.
- The output is closed in one place (the `defer`), so every return path closes it, and readers always see the end.
- This is the common "or-done channel" helper for pipelines. Use it when a stage reads from a channel that someone else may never finish.

```go
func OrDone(done <-chan struct{}, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case <-done:
				return
			case v, ok := <-in:
				if !ok {
					return
				}
				select {
				case out <- v:
				case <-done:
					return
				}
			}
		}
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/channels/20-or-done`.

</details>
