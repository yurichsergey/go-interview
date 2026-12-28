# 15 — Merge any number of channels

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/15-merge-many) · [patterns.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/15-merge-many/patterns.go) · [patterns_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/15-merge-many/patterns_test.go)

## Task

In `patterns.go`, implement `Merge(chans ...<-chan int) <-chan int`. It forwards every value from every input channel to one output channel:

- Values are sent in the order they arrive, so the order across inputs is not fixed.
- Close the output only after every input is closed.
- With no inputs, the output is closed at once.

Exercise 04 of this chapter merged two channels in one `select`. This version takes any number of inputs, so it needs one goroutine per input and a way to wait for all of them. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/patterns/15-merge-many
```

The tests fail until you implement the function.

## Hints

- Start one goroutine per input. Each one ranges over its input and sends every value to the output.
- Count the goroutines with a `sync.WaitGroup`.
- A separate goroutine waits for the group and then closes the output. Do not close the output in the loop, because other goroutines may still send on it.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- One goroutine per input is the simplest correct shape. Each goroutine ends when its input is closed.
- The `WaitGroup` is the only thing that knows when all inputs are done, so the closer waits on it. Closing the output too early would make a send panic.
- The waiting goroutine is needed because `wg.Wait` must not run on the caller's goroutine, which has to return the channel straight away.
- With no inputs, the `WaitGroup` is already at zero, so the closer closes the output at once.

```go
func Merge(chans ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, c := range chans {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range c {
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

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/patterns/15-merge-many`.

</details>
