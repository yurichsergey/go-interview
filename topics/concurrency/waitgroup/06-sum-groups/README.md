# 06 — Sum each group in parallel

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/06-sum-groups) · [waitgroup.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/06-sum-groups/waitgroup.go) · [waitgroup_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/06-sum-groups/waitgroup_test.go)

## Task

In `waitgroup.go`, implement:

- `SumGroups(groups [][]int) []int` — return the sum of each group. Compute each sum in its own goroutine. `result[i]` must be the sum of `groups[i]`, so the order matches the input. For no groups, return an empty, non-nil slice.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/waitgroup/06-sum-groups
```

The tests fail until you implement the function.

## Hints

- Make the result with `make([]int, len(groups))`, the same way as `ParallelMap` in the goroutines chapter.
- Each goroutine writes only its own index.
- Use a `sync.WaitGroup` before you return.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The result is created up front, so each goroutine has a fixed slot to write to. No lock is needed, because no two goroutines write the same element.
- The empty-group case works without a special check: `sums[i]` stays `0`.
- `make` gives an empty, non-nil slice when there are no groups, as the spec requires.

```go
func SumGroups(groups [][]int) []int {
	sums := make([]int, len(groups))

	var wg sync.WaitGroup
	for i, group := range groups {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, n := range group {
				sums[i] += n
			}
		}()
	}
	wg.Wait()
	return sums
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/waitgroup/06-sum-groups`.

</details>
