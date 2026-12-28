# 08 — Two sum in a sorted slice

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/08-lc167-two-sum-sorted) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/08-lc167-two-sum-sorted/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/08-lc167-two-sum-sorted/leetcode_test.go)

## Task

In `leetcode.go`, implement `TwoSumSorted(numbers []int, target int) (int, int, bool)`. `numbers` is sorted in ascending order. Find indices `i < j` with `numbers[i] + numbers[j] == target`.

- Return `i`, `j` and `true` when a pair exists.
- Return `-1, -1, false` when no pair exists.
- Use O(1) extra space, so no map.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/easy/08-lc167-two-sum-sorted
```

The tests fail until you implement the function.

## Hints

- Put one index at the start and one at the end.
- If the sum is too small, move the left index right, since that makes the sum bigger. If it is too large, move the right index left.
- Stop when the indices meet.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Because the slice is sorted, moving the left pointer right can only increase the sum, and moving the right pointer left can only decrease it. That tells you which pointer to move.
- Each step discards one element that cannot be part of a pair, so the scan is O(n) with no extra memory.
- This is the two-pointer pattern. Use it whenever a sorted order tells you which direction to move.

```go
func TwoSumSorted(numbers []int, target int) (int, int, bool) {
	i, j := 0, len(numbers)-1
	for i < j {
		sum := numbers[i] + numbers[j]
		switch {
		case sum == target:
			return i, j, true
		case sum < target:
			i++
		default:
			j--
		}
	}
	return -1, -1, false
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/08-lc167-two-sum-sorted`.

</details>
