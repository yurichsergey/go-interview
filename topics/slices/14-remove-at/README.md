# 14 — Remove an element at an index

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/14-remove-at) · [slices.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/14-remove-at/slices.go) · [slices_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/14-remove-at/slices_test.go)

## Task

In `slices.go`, implement two functions. Assume `0 <= i < len(s)`.

- `RemoveAt(s []int, i int) []int` — remove the element at `i` and **keep the order** of the rest.
- `RemoveAtUnordered(s []int, i int) []int` — remove the element at `i` by **moving the last element into its place**. This is O(1) and does not preserve order. For `[1 2 3 4]` removing index `0` must give exactly `[4 2 3]`.

Both return the new, shorter slice.

## Run the tests

```bash
go test ./topics/slices/14-remove-at
```

## Hints

- To shift the tail left, copy `s[i+1:]` over `s[i:]`. `append` can do this in one line.
- Removing the last element needs no shifting, so handle it the same way.
- The shorter slice is a re-slice, for example `s[:len(s)-1]`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `append(s[:i], s[i+1:]...)` writes the tail `s[i+1:]` onto position `i`, which shifts everything left by one. It returns a slice of length `len(s)-1` that **shares the same backing array** as `s`.
- `RemoveAtUnordered` avoids the shift. Copy the last element into slot `i`, then drop the last slot. This is O(1), which matters for large slices when order does not matter.
- Both functions leave a stale value in the array past the new `len`. For values that hold pointers this keeps memory alive. Exercise 24 shows how to clear that slot.

```go
func RemoveAt(s []int, i int) []int {
	return append(s[:i], s[i+1:]...)
}

func RemoveAtUnordered(s []int, i int) []int {
	last := len(s) - 1
	s[i] = s[last]
	return s[:last]
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/14-remove-at`.

</details>
