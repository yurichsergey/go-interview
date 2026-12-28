# 19 — Parallel find index

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/19-parallel-find-index) · [goroutines.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/19-parallel-find-index/goroutines.go) · [goroutines_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/19-parallel-find-index/goroutines_test.go)

## Task

In `goroutines.go`, implement:

- `ParallelFindIndex(nums []int, pred func(int) bool, workers int) int` — return the smallest index `i` where `pred(nums[i])` is true, or `-1` if there is none. Split `nums` into `workers` chunks, search each chunk in its own goroutine, then combine the results. `workers` is at least 1.

The answer must be the smallest index overall. A later chunk may find a match first, so you cannot just take whichever goroutine finishes first. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/goroutines/19-parallel-find-index
```

The tests fail until you implement the function.

## Hints

- Give each worker a slot in a `found` slice, holding the first match in its chunk or `-1`.
- Chunks are in index order. After `wg.Wait()`, the first slot that is not `-1` holds the smallest index.
- Stop scanning a chunk at its first match. Later values in that chunk cannot be smaller.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each goroutine writes only to `found[w]`, so there is no shared state to lock.
- The ordering is the key point. Chunk `0` covers the smallest indexes, chunk `1` the next ones, and so on. The first chunk with a match contains the smallest matching index, whatever order the goroutines actually finished in.
- A goroutine can stop at its first match, because later indexes in the same chunk are larger.
- The total work is still O(n). Each element is checked at most once, and the chunks run in parallel.

```go
func ParallelFindIndex(nums []int, pred func(int) bool, workers int) int {
	chunk := (len(nums) + workers - 1) / workers
	found := make([]int, workers)
	for w := range found {
		found[w] = -1
	}

	var wg sync.WaitGroup
	for w := range workers {
		start := min(w*chunk, len(nums))
		end := min(start+chunk, len(nums))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := start; i < end; i++ {
				if pred(nums[i]) {
					found[w] = i
					return
				}
			}
		}()
	}
	wg.Wait()

	for _, i := range found {
		if i != -1 {
			return i
		}
	}
	return -1
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/goroutines/19-parallel-find-index`.

</details>
