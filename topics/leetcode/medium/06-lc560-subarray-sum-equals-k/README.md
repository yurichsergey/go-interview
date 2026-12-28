# 06 — Count subarrays with sum k

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/06-lc560-subarray-sum-equals-k) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/06-lc560-subarray-sum-equals-k/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/06-lc560-subarray-sum-equals-k/leetcode_test.go)

## Task

In `leetcode.go`, implement:

- `SubarraySumEquals(nums []int, k int) int` — the number of contiguous, non-empty subarrays whose sum is `k`. `nums` may contain negative numbers, so a sliding window does not work here.

Examples: `[1, 1, 1]` with `k = 2` gives `2`. `[0, 0, 0]` with `k = 0` gives `6`.

Do not change the function signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/06-lc560-subarray-sum-equals-k
```

The tests fail until you implement the function.

## Hints

- The sum of `nums[i..j]` equals `prefix[j+1] - prefix[i]`, where `prefix` is the running sum.
- For each end position, count the earlier prefix sums equal to `prefix - k`. Store how many times each prefix sum has occurred.
- Start with the prefix sum `0` already counted once. This covers subarrays that start at index 0.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Let `prefix` be the sum of everything so far. A subarray that ends here and sums to `k` starts right after an earlier point where the prefix was `prefix - k`.
- `seen[prefix-k]` is the number of such earlier points, so it is added to `count`.
- The map stores counts, not positions, because many earlier prefixes can have the same value. `[0, 0, 0]` with `k = 0` has four equal prefix sums, which is where the answer `6` comes from.
- `seen` starts as `{0: 1}`. This is the empty prefix before the first element, and it lets a subarray that starts at index 0 match.
- Each element is visited once, so the time is O(n).

```go
func SubarraySumEquals(nums []int, k int) int {
	count := 0
	prefix := 0
	seen := map[int]int{0: 1}
	for _, n := range nums {
		prefix += n
		count += seen[prefix-k]
		seen[prefix]++
	}
	return count
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/06-lc560-subarray-sum-equals-k`.

</details>
