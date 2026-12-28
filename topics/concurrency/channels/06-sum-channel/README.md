# 06 — Sum a channel

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/06-sum-channel) · [channels.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/06-sum-channel/channels.go) · [channels_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/06-sum-channel/channels_test.go)

## Task

In `channels.go`, implement:

- `Sum(in <-chan int) int` — read values from `in` until it is closed, and return their total. A channel that is closed with no values gives `0`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/channels/06-sum-channel
```

The tests fail until you implement the function.

## Hints

- `for v := range in` reads until the channel is closed.
- Keep a running total in a variable declared before the loop.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `range` over a channel receives until the channel is closed and empty. The function does not need to know how many values to expect.
- The function reads from a `<-chan int`. It cannot send or close the channel, which the type system enforces (see channels exercise 12).

```go
func Sum(in <-chan int) int {
	total := 0
	for v := range in {
		total += v
	}
	return total
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/channels/06-sum-channel`.

</details>
