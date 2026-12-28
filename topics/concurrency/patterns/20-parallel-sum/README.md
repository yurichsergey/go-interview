# 20 — Sum a slice in parallel chunks

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/20-parallel-sum) · [patterns.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/20-parallel-sum/patterns.go) · [patterns_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/20-parallel-sum/patterns_test.go)

## Task

In `patterns.go`, implement `ParallelSum(xs []int, parts int) int`. It splits `xs` into `parts` chunks, sums each chunk in its own goroutine, and returns the total:

- Make the chunks as equal in size as possible. Splitting at `len(xs) * p / parts` gives even chunks.
- If `parts` is more than `len(xs)`, some chunks are empty, and that is fine.
- A `parts` value of `0` or less counts as `1`.
- The total must match a plain loop over `xs`.

Each goroutine must write to its own element of a results slice, so no two goroutines share a variable. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/patterns/20-parallel-sum
```

The tests fail until you implement the function.

## Hints

- Create `sums := make([]int, parts)`. Goroutine `p` writes only `sums[p]`.
- Chunk `p` runs from `len(xs)*p/parts` up to, but not including, `len(xs)*(p+1)/parts`.
- Add the partial sums at the end, after `wg.Wait`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each goroutine owns one slot of `sums`, so the writes never overlap, and the race detector has nothing to report.
- The boundaries `len(xs)*p/parts` split the slice evenly. The chunks cover every index exactly once, and differ in size by at most one.
- `wg.Wait` makes every partial sum visible before the final loop reads them.
- Parallel sums only help when each chunk is big enough to pay for the goroutine. For small slices, a plain loop is faster.

```go
func ParallelSum(xs []int, parts int) int {
	if parts < 1 {
		parts = 1
	}
	sums := make([]int, parts)
	var wg sync.WaitGroup
	for p := range parts {
		start := len(xs) * p / parts
		end := len(xs) * (p + 1) / parts
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, x := range xs[start:end] {
				sums[p] += x
			}
		}()
	}
	wg.Wait()

	total := 0
	for _, s := range sums {
		total += s
	}
	return total
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/patterns/20-parallel-sum`.

</details>
