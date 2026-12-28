# 16 — Filter in place

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/16-filter-in-place) · [slices.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/16-filter-in-place/slices.go) · [slices_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/16-filter-in-place/slices_test.go)

## Task

In `slices.go`, implement `FilterInPlace(s []int, keep func(int) bool) []int`.

- Keep only the elements for which `keep` returns `true`, in their original order.
- **Reuse the backing array of `s`.** Do not allocate a new slice.
- Return the filtered slice.

## Run the tests

```bash
go test ./topics/slices/16-filter-in-place
```

## Hints

- Keep a counter `n` for the position where the next kept element goes.
- Read `v` before you write to `s[n]`. Think about whether `n` can ever be bigger than the index you are reading.
- The result is `s[:n]`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `n` marks the write position. Each kept element is copied to `s[n]`, and `n` moves forward.
- Because `n` never runs ahead of the read position, every element is read before it can be overwritten. This is the "two pointers, one reads and one writes" pattern.
- The result is the prefix `s[:n]`. The rest of the array still holds old values, but they are outside the returned length.
- The same approach powers `RemoveAll`-style helpers and `slices.DeleteFunc`.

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

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/16-filter-in-place`.

</details>
