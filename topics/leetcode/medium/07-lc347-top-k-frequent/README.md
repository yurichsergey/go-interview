# 07 — Top k most frequent values

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/07-lc347-top-k-frequent) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/07-lc347-top-k-frequent/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/07-lc347-top-k-frequent/leetcode_test.go)

## Task

In `leetcode.go`, implement:

- `TopKFrequent(nums []int, k int) []int` — the `k` values that appear most often, most frequent first. If two values have the same count, the smaller value comes first. If `k` is larger than the number of distinct values, return all of them. For `k <= 0`, return an empty slice that is not `nil`.

Example: `[1, 1, 1, 2, 2, 3]` with `k = 2` gives `[1, 2]`.

Do not change the function signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/07-lc347-top-k-frequent
```

The tests fail until you implement the function.

## Hints

- First count each value with a map, the same way as maps exercise 06.
- Then sort the distinct values. Compare by count first (larger first), and by value second (smaller first) to break ties.
- Clamp `k` to the range `0..len(values)` before slicing.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The map gives the count of each value. The sort order is the spec: count descending, then value ascending. Because the tie-break is part of the comparison, the output is the same on every run, even though map iteration order is random.
- `sort.Slice` takes a `less` function that compares two indices. It reads `counts` by value, so the function needs no extra data.
- Clamping `k` means the slice expression `vals[:k]` never goes out of range. A negative `k` becomes `0`, which gives an empty result.
- `vals` is made with `make`, so the result is non-nil even when `k` is `0`.
- With `n` distinct values the sort is O(n log n). A bucket sort on counts can do better, but the sort is simpler and fast enough for interview use.

```go
func TopKFrequent(nums []int, k int) []int {
	counts := make(map[int]int)
	for _, n := range nums {
		counts[n]++
	}

	vals := make([]int, 0, len(counts))
	for v := range counts {
		vals = append(vals, v)
	}
	sort.Slice(vals, func(i, j int) bool {
		a, b := vals[i], vals[j]
		if counts[a] != counts[b] {
			return counts[a] > counts[b]
		}
		return a < b
	})

	if k < 0 {
		k = 0
	}
	if k > len(vals) {
		k = len(vals)
	}
	return vals[:k]
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/07-lc347-top-k-frequent`.

</details>
