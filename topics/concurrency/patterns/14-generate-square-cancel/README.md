# 14 — A pipeline that stops when told to

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/14-generate-square-cancel) · [patterns.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/14-generate-square-cancel/patterns.go) · [patterns_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/14-generate-square-cancel/patterns_test.go)

## Task

In `patterns.go`, implement two pipeline stages. Each one takes a `done` channel, and stops early when `done` is closed:

- `Generate(done <-chan struct{}, n int) <-chan int` — send the numbers `0` to `n-1`, then close the output.
- `Square(done <-chan struct{}, in <-chan int) <-chan int` — send the square of each value from `in`. Close the output when `in` is closed.

In both, when `done` is closed, stop sending and close the output. A stage that waits on a send without a `done` case leaks its goroutine as soon as its reader leaves. Do not change the names or signatures.

## Run the tests

```bash
go test -race ./topics/concurrency/patterns/14-generate-square-cancel
```

The stubs return closed channels, so the tests fail until you implement both stages.

## Hints

- Each send is a `select` with two cases: send the value, or receive from `done`.
- When `done` fires, `return`. The `defer close(out)` closes the output on that path too.
- `range in` ends when `in` is closed, so `Square` needs no extra check for that.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The `select` on each send is the key. Without the `done` case, a stage blocks forever on a send once nobody is reading, which is a goroutine leak.
- Closing `out` with `defer` means every exit path closes the output, so readers always see the end.
- Passing `done` to every stage lets one close stop the whole pipeline at once.

```go
func Generate(done <-chan struct{}, n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := range n {
			select {
			case out <- i:
			case <-done:
				return
			}
		}
	}()
	return out
}

func Square(done <-chan struct{}, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			select {
			case out <- v * v:
			case <-done:
				return
			}
		}
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/patterns/14-generate-square-cancel`.

</details>
