# 01 — Two sum

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/01-lc1-two-sum) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/01-lc1-two-sum/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/01-lc1-two-sum/leetcode_test.go)

## Task

In `leetcode.go`, implement:

- `TwoSum(nums []int, target int) (int, int, bool)` — find indices `i < j` with `nums[i] + nums[j] == target`. Return the pair with the smallest `j`, and for that `j` the smallest `i`. If there is no such pair, return `-1, -1, false`.

Do not change the function signatures.

## Run the tests

```bash
go test ./topics/leetcode/easy/01-lc1-two-sum
```

The tests fail until you implement the function.

## Hints

- Scan `nums` once. For each element `n` at index `j`, check whether `target - n` was already seen.
- A map from value to index answers that check in one lookup.
- Look up before you store the current value, so a number is never paired with itself.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The map holds each value seen so far, with the index where it appeared. For each `j`, the lookup `seen[target-n]` finds an earlier index that completes the pair.
- The lookup happens before `seen[n] = j`, so `i < j` always holds, and an element is never paired with itself.
- Scanning left to right finds the pair with the smallest `j` first, which matches the spec.
- This is O(n) time. A nested loop that checks every pair would be O(n²).

```go
func TwoSum(nums []int, target int) (int, int, bool) {
	seen := make(map[int]int)
	for j, n := range nums {
		if i, ok := seen[target-n]; ok {
			return i, j, true
		}
		seen[n] = j
	}
	return -1, -1, false
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/01-lc1-two-sum`.

</details>
