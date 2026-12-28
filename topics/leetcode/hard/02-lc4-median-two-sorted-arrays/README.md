# 02 — Median of two sorted arrays

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/hard/02-lc4-median-two-sorted-arrays) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/02-lc4-median-two-sorted-arrays/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/02-lc4-median-two-sorted-arrays/leetcode_test.go)

## Task

In `leetcode.go`, implement `FindMedianSortedArrays(nums1, nums2 []int) float64`. The two slices are sorted. Return the median of all their values together:

- For an odd total, the middle value.
- For an even total, the mean of the two middle values.

`[1, 3]` and `[2]` give `2`. `[1, 2]` and `[3, 4]` give `2.5`. At least one slice is not empty.

Use a binary search on the shorter slice. That gives O(log(min(m, n))), which is faster than merging.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/hard/02-lc4-median-two-sorted-arrays
```

The tests fail until you implement the function.

## Hints

- Split both slices so that the left parts together hold half of all the values. Search for the split point in the shorter slice.
- A split is right when every left value is at most every right value. Check the last value on each side of both splits.
- If the left side is too big, move the split left. If the right side is too small, move it right.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Choosing `i` values from `a` fixes how many values `j` come from `b`, so the left side always has half of the total. The search only has to find the `i` that puts the right values on each side.
- `math.Inf` stands in for a side that has no values, so the comparisons work at the ends of either slice.
- Searching the shorter slice keeps the search range small, which gives the logarithmic bound.

```go
func FindMedianSortedArrays(nums1, nums2 []int) float64 {
	a, b := nums1, nums2
	if len(a) > len(b) {
		a, b = b, a
	}
	m, n := len(a), len(b)
	half := (m + n + 1) / 2

	lo, hi := 0, m
	for lo <= hi {
		i := (lo + hi) / 2
		j := half - i

		aLeft, aRight := math.Inf(-1), math.Inf(1)
		bLeft, bRight := math.Inf(-1), math.Inf(1)
		if i > 0 {
			aLeft = float64(a[i-1])
		}
		if i < m {
			aRight = float64(a[i])
		}
		if j > 0 {
			bLeft = float64(b[j-1])
		}
		if j < n {
			bRight = float64(b[j])
		}

		switch {
		case aLeft > bRight:
			hi = i - 1
		case bLeft > aRight:
			lo = i + 1
		default:
			leftMax := math.Max(aLeft, bLeft)
			if (m+n)%2 == 1 {
				return leftMax
			}
			return (leftMax + math.Min(aRight, bRight)) / 2
		}
	}
	return 0
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/hard/02-lc4-median-two-sorted-arrays`.

</details>
