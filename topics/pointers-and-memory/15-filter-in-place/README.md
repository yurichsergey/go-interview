# 15 — Filter a slice without allocating

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/15-filter-in-place) · [memory.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/15-filter-in-place/memory.go) · [memory_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/15-filter-in-place/memory_test.go)

## Task

A slice shares its array with other slices, so changing the array in place is sometimes the cheapest way to filter. In `memory.go`, implement `FilterInPlace(s []int, keep func(int) bool) []int`:

- Keep the values for which `keep` returns `true`, in their original order.
- Write the kept values into the front of `s`, reusing its array. Do not allocate a new slice.
- Return the kept part: `s[:n]`, where `n` is the number kept.

Because the array is shared, the caller's `s` now holds the kept values at the front. The test checks this. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/pointers-and-memory/15-filter-in-place
```

The tests fail until you implement the function.

## Hints

- Keep a counter `n` for the next free slot at the front. Write `s[n] = v` when `v` is kept.
- Reading `s` with `range` while writing to the front is safe here, because the write index never passes the read index.
- Return `s[:n]`, which is a slice that shares the same array.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The write index `n` never gets ahead of the read position, so the loop reads each value before it can be overwritten.
- Reusing the array means no allocation. The cost is that the caller's slice changes, so this is safe only when the caller does not need the original values.
- `s[:n]` is the result. The elements after `n` still exist, but they hold leftover values, so callers should use the returned slice only.

```go
func FilterInPlace(s []int, keep func(int) bool) []int {
	n := 0
	for _, v := range s {
		if keep(v) {
			s[n] = v
			n++
		}
	}
	return s[:n]
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/pointers-and-memory/15-filter-in-place`.

</details>
