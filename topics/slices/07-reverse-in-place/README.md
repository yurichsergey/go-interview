# 07 — Reverse a slice in place

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/07-reverse-in-place) · [slices.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/07-reverse-in-place/slices.go) · [slices_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/07-reverse-in-place/slices_test.go)

## Task

In `slices.go`, implement `Reverse(s []int)`, which reverses the elements of `s` **in place**. It returns nothing and must not allocate a new slice.

Empty and one-element slices must not panic.

## Run the tests

```bash
go test ./topics/slices/07-reverse-in-place
```

## Hints

- Use two indexes, one at the start and one at the end, and swap them while they move toward the middle.
- The loop should stop when the indexes meet or cross.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The function changes the elements of the slice it receives. Because a slice header points at a shared array, the caller sees the result without a return value.
- Two pointers (`i` from the left, `j` from the right) swap pairs. The loop runs `len/2` times.
- For an empty slice `j` starts at `-1`, and `i < j` is false straight away, so there is no panic.
- `TestReverseIsInPlace` checks that the backing array is the same before and after. That is the "in place" part.

```go
func Reverse(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/07-reverse-in-place`.

</details>
