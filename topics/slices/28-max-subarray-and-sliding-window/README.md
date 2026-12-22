# 28 — Maximum subarray and sliding-window maximum

**Difficulty:** Hard · **Type:** Implement

## Task

In `slices.go`, implement two functions.

1. `MaxSubarray(nums []int) int` — the largest sum of a contiguous, non-empty part of `nums`. `nums` is not empty. For `[-2 1 -3 4 -1 2 1 -5 4]` the answer is `6`, from `[4 -1 2 1]`.
2. `MaxSlidingWindow(nums []int, k int) []int` — the maximum of every window of `k` consecutive elements. The result has `len(nums)-k+1` values. Run in **O(n)**, not O(n·k). For `[1 3 -1 -3 5 3 6 7]` with `k = 3` the answer is `[3 3 5 5 6 7]`.

## Run the tests

```bash
go test ./topics/slices/28-max-subarray-and-sliding-window
```

## Hints

- **MaxSubarray (Kadane):** keep the best sum that ends at the current element. At each step decide whether to extend the previous run or start over at the current element.
- **MaxSlidingWindow:** keep a deque of indexes. Drop smaller values from its back when a new value arrives, and drop indexes that have left the window from its front.
- Store indexes, not values, so you can tell when an element has left the window.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

*MaxSubarray (Kadane's algorithm):*

- `cur` is the best sum of a subarray that ends at the current position. Either extend the previous one (`cur + v`) or start fresh at `v`.
- `best` tracks the overall maximum.
- Starting from `nums[0]` (instead of 0) means all-negative input works: the answer is the largest single element.
- O(n) time, O(1) extra space.

*MaxSlidingWindow (monotonic deque):*

- A naive scan of every window is O(n·k). The deque keeps only the indexes that could still be a window maximum.
- The deque stores indexes whose values are in decreasing order. When a new value arrives, it removes all smaller values from the back, because the new value is larger and will stay in the window at least as long.
- The front is the maximum of the current window. When it moves out of the window (`dq[0] <= i-k`), it is removed from the front.
- Each index is added and removed at most once, so the total time is O(n).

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

func MaxSlidingWindow(nums []int, k int) []int {
	var result []int
	var dq []int

	for i, v := range nums {
		for len(dq) > 0 && nums[dq[len(dq)-1]] <= v {
			dq = dq[:len(dq)-1]
		}
		dq = append(dq, i)

		if dq[0] <= i-k {
			dq = dq[1:]
		}

		if i >= k-1 {
			result = append(result, nums[dq[0]])
		}
	}
	return result
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/28-max-subarray-and-sliding-window`.

</details>
