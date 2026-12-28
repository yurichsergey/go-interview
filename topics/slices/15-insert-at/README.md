# 15 — Insert an element at an index

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/15-insert-at) · [slices.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/15-insert-at/slices.go) · [slices_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/15-insert-at/slices_test.go)

## Task

In `slices.go`, implement `InsertAt(s []int, i int, v int) []int`. It inserts `v` at index `i` and shifts the elements from `i` onward one position to the right. Assume `0 <= i <= len(s)`. Return the new slice.

Inserting at `i == len(s)` appends. Inserting into a `nil` slice must work.

## Run the tests

```bash
go test ./topics/slices/15-insert-at
```

## Hints

- Grow the slice by one first. `append(s, 0)` does this, and it reuses the array when there is capacity.
- `copy` moves the tail right. Be careful about which range you copy from and to.
- Then write `v` at index `i`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `append(s, 0)` makes room for one more element. Its value does not matter, because it gets overwritten.
- `copy(s[i+1:], s[i:])` moves `s[i:]` one slot to the right. `copy` handles overlapping ranges correctly (see exercise 12), so this works in one call.
- Then `s[i] = v` fills the gap.
- A common alternative is `append(s[:i], append([]int{v}, s[i:]...)...)`. It is correct but allocates a temporary slice on every call. The version above allocates only when `cap` is exceeded.

```go
func InsertAt(s []int, i int, v int) []int {
	s = append(s, 0)
	copy(s[i+1:], s[i:])
	s[i] = v
	return s
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/15-insert-at`.

</details>
