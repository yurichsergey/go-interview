# 02 — Remove duplicates from a sorted slice

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/02-lc26-remove-duplicates) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/02-lc26-remove-duplicates/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/02-lc26-remove-duplicates/leetcode_test.go)

## Task

In `leetcode.go`, implement `DedupSorted(s []int) []int`.

- The input is sorted in ascending order.
- Remove duplicate values **in place**, keeping one copy of each value.
- Return the shortened slice. `[1 1 2 3 3]` becomes `[1 2 3]`.

## Run the tests

```bash
go test ./topics/leetcode/easy/02-lc26-remove-duplicates
```

## Hints

- Because the input is sorted, duplicates are next to each other. You only need to compare with the last value you kept.
- Keep a counter `n` for the number of kept values, as in slices exercise 16.
- Start at index 1, since the first element is always kept.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The first element is always kept, so `n` starts at `1`.
- For each later value `v`, compare it with `s[n-1]`, the last value kept. If it differs, it is new: write it to `s[n]` and advance `n`.
- Sorting guarantees that equal values are adjacent. Without sorting you would need a map or a nested loop, and extra memory.
- The empty case returns early, so `s[0]` is never read.

```go
func DedupSorted(s []int) []int {
	if len(s) == 0 {
		return s
	}
	n := 1
	for _, v := range s[1:] {
		if v != s[n-1] {
			s[n] = v
			n++
		}
	}
	return s[:n]
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/02-lc26-remove-duplicates`.

</details>
