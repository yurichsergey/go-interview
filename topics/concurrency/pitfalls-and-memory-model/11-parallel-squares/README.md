# 11 — Write each result to its own slot

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/11-parallel-squares) · [pitfalls.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/11-parallel-squares/pitfalls.go) · [pitfalls_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/11-parallel-squares/pitfalls_test.go)

## Task

In `pitfalls.go`, implement `ParallelSquares(xs []int) []int`. It returns the square of each element, computing each one in its own goroutine.

- `out[i]` must be `xs[i]` squared, so the order matches the input.
- Each goroutine writes only its own element. No two goroutines write the same memory, so no mutex is needed.
- For a nil or empty input, return an empty slice.

Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/pitfalls-and-memory-model/11-parallel-squares
```

The tests fail until you implement the function. The race detector is the important check here.

## Hints

- Allocate `out := make([]int, len(xs))` before the loop, so the slots exist.
- Go 1.22 gives each loop iteration its own `i` and `x`, so the goroutines can use them directly.
- Wait for every goroutine with a `sync.WaitGroup` before you return.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each goroutine owns one index, so there is nothing to lock. Two writes to different elements of a slice do not race.
- The `WaitGroup` makes every write visible before the function returns.
- Writing to a shared variable such as `total` from every goroutine would be a race. Give each worker its own slot, and combine the results afterwards.

```go
func ParallelSquares(xs []int) []int {
	out := make([]int, len(xs))
	var wg sync.WaitGroup
	for i, x := range xs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = x * x
		}()
	}
	wg.Wait()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/pitfalls-and-memory-model/11-parallel-squares`.

</details>
