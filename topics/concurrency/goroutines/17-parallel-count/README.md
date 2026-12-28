# 17 — Parallel count

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/17-parallel-count) · [goroutines.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/17-parallel-count/goroutines.go) · [goroutines_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/17-parallel-count/goroutines_test.go)

## Task

In `goroutines.go`, implement:

- `ParallelCount(words []string, pred func(string) bool, workers int) int` — return how many words satisfy `pred`. Split `words` into `workers` chunks, count the matches in each chunk in its own goroutine, and add the counts. `workers` is at least 1. For no words, return `0`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/goroutines/17-parallel-count
```

The tests fail until you implement the function.

## Hints

- This is the same chunking as exercise 05 (`ParallelSum`). Clamp the chunk bounds with `min` so that more workers than words is safe.
- Give each worker its own counter in a slice, and add them up after `wg.Wait()`.
- A shared `int` that every goroutine increments would be a data race, and the race detector would report it.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each worker counts into `counts[w]`, which only it writes. The total is added up after `Wait`, so no atomic or lock is needed.
- The bounds are clamped with `min`, so a chunk can be empty without slicing past the end.
- A version with a shared counter and `atomic.Int64` would also be correct. The per-worker slice is simpler and avoids contention on one variable.

```go
func ParallelCount(words []string, pred func(string) bool, workers int) int {
	chunk := (len(words) + workers - 1) / workers
	counts := make([]int, workers)

	var wg sync.WaitGroup
	for w := range workers {
		start := min(w*chunk, len(words))
		end := min(start+chunk, len(words))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, word := range words[start:end] {
				if pred(word) {
					counts[w]++
				}
			}
		}()
	}
	wg.Wait()

	total := 0
	for _, c := range counts {
		total += c
	}
	return total
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/goroutines/17-parallel-count`.

</details>
