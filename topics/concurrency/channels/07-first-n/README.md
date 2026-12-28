# 07 — Take the first n values

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/07-first-n) · [channels.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/07-first-n/channels.go) · [channels_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/07-first-n/channels_test.go)

## Task

In `channels.go`, implement:

- `FirstN(in <-chan int, n int) []int` — read at most `n` values from `in`, and return them in order. Stop reading after `n` values, so any values after them stay in the channel. If `in` closes first, return what you have. For `n <= 0`, return `nil` and read nothing.

Do not change the signature. The test checks that you did not read more than you needed.

## Run the tests

```bash
go test ./topics/concurrency/channels/07-first-n
```

The tests fail until you implement the function.

## Hints

- A loop that counts the values you have collected is enough. You do not need `range`, because `range` would read until the channel closes.
- The two-value receive `v, ok := <-in` tells you when the channel has closed.
- Check the count before each receive, so you never take an extra value.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The loop condition `len(out) < n` is checked before each receive. That is what stops the function from consuming value number `n+1`.
- `range` cannot be used here, because it would read the whole channel.
- With `n <= 0` the loop never runs, so `out` stays `nil` and nothing is read.

```go
func FirstN(in <-chan int, n int) []int {
	var out []int
	for len(out) < n {
		v, ok := <-in
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/channels/07-first-n`.

</details>
