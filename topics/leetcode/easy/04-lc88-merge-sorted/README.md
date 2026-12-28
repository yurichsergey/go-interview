# 04 — Merge two sorted slices

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/04-lc88-merge-sorted) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/04-lc88-merge-sorted/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/04-lc88-merge-sorted/leetcode_test.go)

## Task

In `leetcode.go`, implement `MergeSorted(a, b []int) []int`.

- `a` and `b` are sorted in ascending order.
- Return a **new** sorted slice with all the elements of both.
- Do not modify `a` or `b`.
- Handle `nil` and empty inputs.

## Run the tests

```bash
go test ./topics/leetcode/easy/04-lc88-merge-sorted
```

## Hints

- Keep two indexes, `i` for `a` and `j` for `b`. At each step, take the smaller of `a[i]` and `b[j]`.
- When one input runs out, the other one's remaining elements are already sorted. Append them all.
- Allocate the result once with `make([]int, 0, len(a)+len(b))`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- This is the merge step of merge sort, so the time is O(len(a) + len(b)).
- `make(..., 0, len(a)+len(b))` gives the output its final capacity up front. No reallocation happens during the merge.
- The loop takes the smaller head each time, using `<=` so equal elements keep their order (the merge is stable).
- Once one input is exhausted, `append(out, a[i:]...)` copies the rest in one call. Only one of the two tails is non-empty at that point.

```go
func MergeSorted(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			out = append(out, a[i])
			i++
		} else {
			out = append(out, b[j])
			j++
		}
	}
	out = append(out, a[i:]...)
	out = append(out, b[j:]...)
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/04-lc88-merge-sorted`.

</details>
