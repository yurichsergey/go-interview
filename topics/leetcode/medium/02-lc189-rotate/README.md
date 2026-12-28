# 02 — Rotate a slice in place

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/02-lc189-rotate) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/02-lc189-rotate/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/02-lc189-rotate/leetcode_test.go)

## Task

In `leetcode.go`, implement `Rotate(s []int, k int)`, which rotates `s` **to the right** by `k` positions, in place.

- `Rotate([1 2 3 4 5], 2)` makes `s` equal `[4 5 1 2 3]`.
- `k` may be larger than `len(s)`.
- An empty slice must not panic.
- Use O(1) extra memory. Do not allocate a rotated copy.

## Run the tests

```bash
go test ./topics/leetcode/medium/02-lc189-rotate
```

## Hints

- Reduce `k` with `k % len(s)` first.
- Reversing parts of a slice gives a rotation. Reverse the first `len-k` elements, reverse the last `k`, then reverse the whole slice.
- You can write a small `reverse` helper, or reuse the logic from slices exercise 07.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- After `k %= len(s)`, the last `k` elements have to move to the front.
- Reversing the two parts separately and then the whole slice gives the rotation. For `[1 2 3 4 5]` with `k = 2`:
  - reverse `[1 2 3]` → `[3 2 1 4 5]`
  - reverse `[4 5]` → `[3 2 1 5 4]`
  - reverse all → `[4 5 1 2 3]`
- This takes O(n) time and O(1) extra space. The naive approach, copying into a new slice, is simpler but uses O(n) extra memory.
- Taking `k % len(s)` also handles `k == len(s)` (no change) and `k > len(s)`. The early return covers the empty slice, where `% 0` would panic.

```go
func Rotate(s []int, k int) {
	if len(s) == 0 {
		return
	}
	k %= len(s)
	reverse(s[:len(s)-k])
	reverse(s[len(s)-k:])
	reverse(s)
}

func reverse(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/02-lc189-rotate`.

</details>
