# 08 — Contains and IndexOf

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/08-contains-and-index) · [slices.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/08-contains-and-index/slices.go) · [slices_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/08-contains-and-index/slices_test.go)

## Task

In `slices.go`, implement:

- `IndexOf(s []int, x int) int` — the index of the **first** occurrence of `x`, or `-1` if it is not there.
- `Contains(s []int, x int) bool` — `true` if `x` is in `s`. Reuse `IndexOf` if you can.

## Run the tests

```bash
go test ./topics/slices/08-contains-and-index
```

## Hints

- `for i, v := range s` gives you both the index and the value.
- Return as soon as you find a match. The first match is the one you need.
- The standard library has `slices.Index` and `slices.Contains`. Write your own version first, then compare.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A linear scan is the only option for an unsorted slice. It costs O(n) time and O(1) extra space.
- Returning on the first match gives the "first occurrence" rule for free.
- `nil` needs no special case: `range` over `nil` does nothing, so the function returns `-1`.
- `Contains` is written in terms of `IndexOf`, so the logic lives in one place.

```go
func IndexOf(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}

func Contains(s []int, x int) bool {
	return IndexOf(s, x) >= 0
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/08-contains-and-index`.

</details>
