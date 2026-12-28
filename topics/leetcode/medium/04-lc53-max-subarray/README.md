# 04 — Maximum subarray (Kadane)

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/04-lc53-max-subarray) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/04-lc53-max-subarray/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/04-lc53-max-subarray/leetcode_test.go)

## Task

In `leetcode.go`, implement:

- `MaxSubarray(nums []int) int` — the largest sum of a contiguous, non-empty part of `nums`. `nums` is not empty. For `[-2 1 -3 4 -1 2 1 -5 4]` the answer is `6`, from `[4 -1 2 1]`.

Run it in **O(n)** time. Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/04-lc53-max-subarray
```

The tests fail until you implement the function.

## Hints

- Keep the best sum that ends at the current element. At each step, decide whether to extend the previous run or start over at the current element.
- Start from `nums[0]`, not from `0`. Then an all-negative input still works.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `cur` is the best sum of a subarray that ends at the current position. Either extend the previous one (`cur + v`) or start fresh at `v`.
- `best` tracks the overall maximum.
- Starting from `nums[0]` (instead of 0) means all-negative input works: the answer is the largest single element.
- O(n) time, O(1) extra space.

```go
func MaxSubarray(nums []int) int {
	best := nums[0]
	cur := nums[0]
	for _, v := range nums[1:] {
		cur = max(v, cur+v)
		best = max(best, cur)
	}
	return best
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/04-lc53-max-subarray`.

</details>
