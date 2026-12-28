# 10 — Merge intervals

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/10-lc56-merge-intervals) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/10-lc56-merge-intervals/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/10-lc56-merge-intervals/leetcode_test.go)

## Task

In `leetcode.go`, implement `Merge(intervals [][2]int) [][2]int`. An interval is `[start, end]`. Merge every pair that overlaps or touches, and return the merged intervals sorted by start.

- `[1,3]` and `[2,6]` overlap, so they become `[1,6]`.
- `[1,4]` and `[4,5]` touch, so they become `[1,5]`.
- The input may be unsorted. Do not change it.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/10-lc56-merge-intervals
```

The tests fail until you implement the function.

## Hints

- Sort a copy of the intervals by start. Then overlapping intervals are next to each other.
- Walk the sorted list. Extend the last merged interval when the next one starts at or before its end.
- `slices.SortFunc` sorts with a comparison function. Use `slices.Clone` first, so the input stays unchanged.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Sorting by start means a new interval can only overlap the most recent merged one. Only that one needs checking.
- The merged interval's end takes the larger of the two ends, so an interval that is fully inside another does not shrink it.
- The clone keeps the caller's slice in its original order, which the test checks.

```go
func Merge(intervals [][2]int) [][2]int {
	sorted := slices.Clone(intervals)
	slices.SortFunc(sorted, func(a, b [2]int) int { return a[0] - b[0] })

	var out [][2]int
	for _, iv := range sorted {
		if n := len(out); n > 0 && iv[0] <= out[n-1][1] {
			out[n-1][1] = max(out[n-1][1], iv[1])
			continue
		}
		out = append(out, iv)
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/10-lc56-merge-intervals`.

</details>
