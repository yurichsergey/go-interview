# 20 — Read until the input ends or a stop signal arrives

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/20-collect-until-stop) · [pitfalls.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/20-collect-until-stop/pitfalls.go) · [pitfalls_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/20-collect-until-stop/pitfalls_test.go)

## Task

In `pitfalls.go`, implement `Collect(in <-chan int, stop <-chan struct{}) []int`. It reads values from `in` and returns them in order. It stops when either:

- `in` is closed, or
- `stop` is closed.

If `stop` is already closed, return an empty result straight away, without waiting for `in`. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/pitfalls-and-memory-model/20-collect-until-stop
```

The tests fail until you implement the function.

## Hints

- A loop around a `select` with two cases, one on `stop` and one on `in`, does the job.
- Receive with `v, ok := <-in`. When `ok` is `false`, the input is closed, so stop reading.
- Check `stop` in the same `select` as `in`, so a closed `stop` wins over a value that is not ready yet.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The `select` waits on both channels, so whichever signal comes first ends the loop. A closed `stop` is always ready, so it wins over a `in` that has nothing to give.
- The `ok` check handles the input being closed. Without it, the loop would keep appending zero values forever.
- Every exit path returns the values collected so far, so a caller can use a partial result.
- This is the general form of reading a stream until a cancel signal. In real code the `stop` channel is usually `ctx.Done()` from a context.

```go
func Collect(in <-chan int, stop <-chan struct{}) []int {
	var out []int
	for {
		select {
		case <-stop:
			return out
		case v, ok := <-in:
			if !ok {
				return out
			}
			out = append(out, v)
		}
	}
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/pitfalls-and-memory-model/20-collect-until-stop`.

</details>
