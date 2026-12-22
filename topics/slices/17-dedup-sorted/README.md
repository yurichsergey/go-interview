# 17 — Remove duplicates from a sorted slice

**Difficulty:** Medium · **Type:** Implement

## Task

In `slices.go`, implement `DedupSorted(s []int) []int`.

- The input is sorted in ascending order.
- Remove duplicate values **in place**, keeping one copy of each value.
- Return the shortened slice. `[1 1 2 3 3]` becomes `[1 2 3]`.

## Run the tests

```bash
go test ./topics/slices/17-dedup-sorted
```

## Hints

- Because the input is sorted, duplicates are next to each other. You only need to compare with the last value you kept.
- Keep a counter `n` for the number of kept values, as in exercise 16.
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

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/17-dedup-sorted`.

</details>
