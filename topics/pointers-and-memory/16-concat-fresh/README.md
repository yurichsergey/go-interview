# 16 — Concatenate into a fresh array

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/16-concat-fresh) · [memory.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/16-concat-fresh/memory.go) · [memory_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/16-concat-fresh/memory_test.go)

## Task

`append(a, b...)` can write into the array of `a` when there is room, which the caller may not expect. In `memory.go`, implement `Concat(a, b []int) []int`. It returns a new slice with the values of `a` followed by the values of `b`.

- The result must have its own array. Changing the result must not change `a` or `b`, and changing `a` or `b` later must not change the result.
- For two empty inputs, return an empty slice.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/pointers-and-memory/16-concat-fresh
```

The tests fail until you implement the function.

## Hints

- Allocate the result with `make([]int, 0, len(a)+len(b))`. The capacity is exactly what is needed, so the array is not shared with `a`.
- `append(out, a...)` and `append(out, b...)` copy the values in.
- Do not write `out := a` and then append. That would write into `a`'s array when it has spare capacity.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `make` gives the result a new array, so nothing it holds is shared with `a` or `b`.
- Giving the capacity up front means the two appends never reallocate.
- Starting from `a` and appending would be a shortcut that can break the caller, as exercise 04 in this chapter showed. Creating the array yourself avoids the shared-array problem.

```go
func Concat(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b))
	out = append(out, a...)
	out = append(out, b...)
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/pointers-and-memory/16-concat-fresh`.

</details>
