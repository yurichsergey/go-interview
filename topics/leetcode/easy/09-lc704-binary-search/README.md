# 09 — Binary search

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/09-lc704-binary-search) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/09-lc704-binary-search/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/09-lc704-binary-search/leetcode_test.go)

## Task

In `leetcode.go`, implement `Search(nums []int, target int) int`. `nums` is sorted in ascending order with no duplicates. Return the index of `target`, or `-1` when it is missing. The run time must be O(log n).

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/easy/09-lc704-binary-search
```

The tests fail until you implement the function.

## Hints

- Keep a range `lo..hi` that still might hold the target.
- Compare the middle element with the target. If it is smaller, the target is to the right. If it is larger, it is to the left.
- Compute the middle as `lo + (hi-lo)/2`. It avoids overflow in other languages, and it is a good habit in Go too.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each step halves the range, because the middle element rules out one side. That gives O(log n).
- The loop stops when `lo` passes `hi`, which means the range is empty and the target is missing.
- `lo + (hi-lo)/2` is the safe form of the midpoint.

```go
func Search(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		switch {
		case nums[mid] == target:
			return mid
		case nums[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/09-lc704-binary-search`.

</details>
