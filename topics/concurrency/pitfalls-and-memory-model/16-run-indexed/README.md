# 16 — Pass loop values into a goroutine

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/16-run-indexed) · [pitfalls.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/16-run-indexed/pitfalls.go) · [pitfalls_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/16-run-indexed/pitfalls_test.go)

## Task

In `pitfalls.go`, implement `RunIndexed(ids []int) []int`. It starts one goroutine per id. Each goroutine computes `id * 10` and writes it to the slot for its index:

- `out[i]` is `ids[i] * 10`, in the same order as the input.
- Pass the index and the id to the goroutine as arguments. Do not let it read the loop variables directly.
- For a nil or empty input, return an empty slice.

Go 1.22 gave each loop iteration its own variables, so reading them directly is now safe. The lesson here is to pass values explicitly, which makes the code clear in any Go version. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/pitfalls-and-memory-model/16-run-indexed
```

The tests fail until you implement the function.

## Hints

- Make `out := make([]int, len(ids))` before the loop.
- The goroutine literal can take two parameters, `func(i, id int) { ... }(i, id)`.
- Wait for the goroutines with a `sync.WaitGroup`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each goroutine gets its own copies of `i` and `id` as arguments. The values are fixed when the goroutine starts, so later loop steps cannot change them.
- Before Go 1.22, every iteration shared one loop variable, so all goroutines might see the last value. Passing arguments avoids that bug in any version.
- Each goroutine writes one slot, so the writes do not overlap, and the `WaitGroup` makes them visible when the function returns.

```go
func RunIndexed(ids []int) []int {
	out := make([]int, len(ids))
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func(i, id int) {
			defer wg.Done()
			out[i] = id * 10
		}(i, id)
	}
	wg.Wait()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/pitfalls-and-memory-model/16-run-indexed`.

</details>
