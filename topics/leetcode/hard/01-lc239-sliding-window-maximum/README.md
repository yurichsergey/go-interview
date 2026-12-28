# 01 — Sliding window maximum

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/hard/01-lc239-sliding-window-maximum) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/01-lc239-sliding-window-maximum/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/01-lc239-sliding-window-maximum/leetcode_test.go)

## Task

In `leetcode.go`, implement:

- `MaxSlidingWindow(nums []int, k int) []int` — the maximum of every window of `k` consecutive elements. The result has `len(nums)-k+1` values. Assume `1 <= k <= len(nums)`. For `[1 3 -1 -3 5 3 6 7]` with `k = 3` the answer is `[3 3 5 5 6 7]`.

Run it in **O(n)**, not O(n·k). Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/hard/01-lc239-sliding-window-maximum
```

The tests fail until you implement the function.

## Hints

- Keep a deque (a slice used from both ends) of indexes. When a new value arrives, drop smaller values from its back.
- Drop an index from the front when it has left the window.
- Store indexes, not values, so you can tell when an element has left the window.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A naive scan of every window is O(n·k). The deque keeps only the indexes that could still be a window maximum.
- The deque stores indexes whose values are in decreasing order. When a new value arrives, it removes all smaller values from the back, because the new value is larger and will stay in the window at least as long.
- The front is the maximum of the current window. When it moves out of the window (`dq[0] <= i-k`), it is removed from the front.
- Each index is added and removed at most once, so the total time is O(n).

```go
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

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/hard/01-lc239-sliding-window-maximum`.

</details>
