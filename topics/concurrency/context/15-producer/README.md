# 15 — A producer that stops on cancel

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/15-producer) · [context.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/15-producer/context.go) · [context_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/15-producer/context_test.go)

## Task

In `context.go`, implement:

- `Producer(ctx context.Context, values ...int) <-chan int` — send `values` in order to the returned channel, then close it. If `ctx` is done first, stop sending and close the channel.

The send must also watch `ctx`. A plain `out <- v` would block forever if the reader had stopped, and the goroutine would leak. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/context/15-producer
```

The tests fail until you implement the function.

## Hints

- Start a goroutine that sends and closes the channel. Use `defer close(out)` so the channel is closed on every path.
- Each send is a `select` with two cases: `out <- v` and `<-ctx.Done()`.
- When the context wins, return from the goroutine.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each send waits for either a reader or cancellation. Without the `ctx.Done()` case, a producer whose reader has left would block on `out <- v` forever. That is a goroutine leak, and it is the reason context exists.
- The channel is closed by the producer, which is the only sender, so readers always see the end.
- The test cancels in the middle of a long list. The producer must stop, so most of the values are never sent.

```go
func Producer(ctx context.Context, values ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, v := range values {
			select {
			case out <- v:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/context/15-producer`.

</details>
