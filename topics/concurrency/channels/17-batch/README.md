# 17 — Batch values from a channel

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/17-batch) · [channels.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/17-batch/channels.go) · [channels_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/17-batch/channels_test.go)

## Task

In `channels.go`, implement:

- `Batch(in <-chan int, size int) <-chan []int` — read values from `in` and send them in slices of `size`. The last slice holds whatever is left and can be shorter. When `in` closes, send the leftover values (if any) and close the output. `size` is at least 1.

For example, the values `1..5` with `size` 2 are sent as `[1 2]`, `[3 4]`, `[5]`. Run the work in a goroutine. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/channels/17-batch
```

The tests fail until you implement the function.

## Hints

- Keep the current batch in a local slice. Append each value to it.
- When the batch reaches `size`, send it and start a new one.
- After the loop, send the batch if it is not empty. A channel that closes with nothing left should send no empty batch.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The batch is sent when it is full, so the consumer gets values as soon as there are enough of them.
- `batch = nil` starts a new slice after a send. If the code reused the same backing array (for example with `batch = batch[:0]`), the consumer could see the values change while it still holds the old batch.
- The final `if len(batch) > 0` covers the partial batch. Without it, the last values would be lost, or an empty batch would be sent for an input whose length is a multiple of `size`.

```go
func Batch(in <-chan int, size int) <-chan []int {
	out := make(chan []int)
	go func() {
		defer close(out)
		var batch []int
		for v := range in {
			batch = append(batch, v)
			if len(batch) == size {
				out <- batch
				batch = nil
			}
		}
		if len(batch) > 0 {
			out <- batch
		}
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/channels/17-batch`.

</details>
