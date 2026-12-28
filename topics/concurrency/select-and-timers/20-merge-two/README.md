# 20 — Merge two channels into one

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/20-merge-two) · [timers.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/20-merge-two/timers.go) · [timers_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/20-merge-two/timers_test.go)

## Task

In `timers.go`, implement `Merge(a, b <-chan int) <-chan int`. It returns one channel that carries every value from `a` and `b`:

- Forward values as they arrive, so neither input waits for the other.
- Close the output only after both inputs are closed.

The order between the two inputs is not fixed, so the test sorts the results before it compares them. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/select-and-timers/20-merge-two
```

The tests fail until you implement the function.

## Hints

- Start a goroutine that loops on a `select` with one case for each input.
- When an input reports `ok == false`, it is closed. Set its variable to `nil`, so its case never fires again.
- The loop ends when both variables are `nil`. Close the output with `defer`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The `select` takes whichever input has a value, so a slow channel never holds back a fast one.
- Setting a closed input to `nil` turns its case off. A closed channel would otherwise be ready forever and keep the loop busy.
- The loop ends only when both inputs are closed, and the `defer` closes the output on that path.
- The same shape merges any number of channels with a counter, or with a `sync.WaitGroup` and one goroutine per input (a fan-in). Two inputs fit in one `select`.

```go
func Merge(a, b <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for a != nil || b != nil {
			select {
			case v, ok := <-a:
				if !ok {
					a = nil
					continue
				}
				out <- v
			case v, ok := <-b:
				if !ok {
					b = nil
					continue
				}
				out <- v
			}
		}
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/select-and-timers/20-merge-two`.

</details>
