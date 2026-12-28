# 06 — Sum and Max

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/06-sum-and-max) · [slices.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/06-sum-and-max/slices.go) · [slices_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/06-sum-and-max/slices_test.go)

## Task

In `slices.go`, implement:

- `Sum(nums []int) int` — the sum of all elements. Return `0` for an empty slice.
- `Max(nums []int) (int, bool)` — the largest element and `true`. For an empty slice return `0, false`.

Do not change the function signatures.

## Run the tests

```bash
go test ./topics/slices/06-sum-and-max
```

The tests fail until you implement the functions.

## Hints

- A `for _, n := range nums` loop visits every element.
- For `Max`, start from the first element, then compare the rest. Think about what to do when the slice is empty.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Both functions only read the slice, so they work for `nil` and empty slices without special care. `range` over a `nil` slice runs zero times.
- `Max` needs an explicit empty check, because there is no first element to start from. The `bool` return value lets the caller tell "no elements" apart from "the maximum is 0".

```go
func Sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func Max(nums []int) (int, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	m := nums[0]
	for _, n := range nums[1:] {
		if n > m {
			m = n
		}
	}
	return m, true
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/06-sum-and-max`.

</details>
