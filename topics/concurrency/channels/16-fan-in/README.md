# 16 — Fan-in

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/16-fan-in) · [channels.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/16-fan-in/channels.go) · [channels_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/16-fan-in/channels_test.go)

## Task

Fan-in merges several channels into one. In `channels.go`, implement:

- `FanIn(chs ...<-chan int) <-chan int` — return one channel that receives every value from every input. The order is not defined. The output is closed after every input has been closed and drained. With no inputs, the output is closed straight away.

Read each input in its own goroutine. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/channels/16-fan-in
```

The tests fail until you implement the function.

## Hints

- Start one goroutine per input. Each one reads its input with `range` and sends every value to the output.
- A `sync.WaitGroup` counts the forwarding goroutines. Close the output only after `Wait` returns, in a goroutine of its own.
- Closing the output inside a forwarding goroutine would be a bug: the other inputs would then panic when they send.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each input has its own forwarder, so no input waits for another. The values come out in whatever order the forwarders run.
- Only one goroutine closes `out`, and only after all the forwarders are done. Closing it from a forwarder would make the other forwarders panic on send ("send on closed channel").
- With no inputs, the WaitGroup count is zero, so the closer goroutine closes `out` at once.

```go
func FanIn(chs ...<-chan int) <-chan int {
	out := make(chan int)

	var wg sync.WaitGroup
	for _, ch := range chs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range ch {
				out <- v
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/channels/16-fan-in`.

</details>
