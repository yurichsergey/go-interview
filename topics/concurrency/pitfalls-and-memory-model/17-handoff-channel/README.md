# 17 — Hand a result back on a channel

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/17-handoff-channel) · [pitfalls.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/17-handoff-channel/pitfalls.go) · [pitfalls_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/17-handoff-channel/pitfalls_test.go)

## Task

In `pitfalls.go`, implement `Handoff(in int) int`. It does the work in another goroutine, and returns the result through a channel:

- Compute `in * 2` in a new goroutine.
- Send the result on a channel, and receive it in `Handoff`.
- Return the value. Do not use a mutex or a shared variable for the result.

For example, `Handoff(4)` is `8`, and `Handoff(-3)` is `-6`. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/pitfalls-and-memory-model/17-handoff-channel
```

The tests fail until you implement the function.

## Hints

- `done := make(chan int)` is enough. The receive waits for the goroutine to send.
- Start the goroutine before the receive, so it has something to do.
- The send happens before the receive completes, so the value is safe to read.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The channel carries the result from the goroutine to the caller. It also orders the two steps: the receive waits until the send has happened.
- Under the Go memory model, the write inside the goroutine is visible to the caller after the receive. That is why no mutex is needed.
- Handing a value over a channel is usually clearer than sharing a variable and locking it. It also documents who owns the value at each step.

```go
func Handoff(in int) int {
	done := make(chan int)
	go func() {
		done <- in * 2
	}()
	return <-done
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/pitfalls-and-memory-model/17-handoff-channel`.

</details>
