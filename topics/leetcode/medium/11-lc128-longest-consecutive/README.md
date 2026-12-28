# 11 — Longest consecutive sequence

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/11-lc128-longest-consecutive) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/11-lc128-longest-consecutive/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/11-lc128-longest-consecutive/leetcode_test.go)

## Task

In `leetcode.go`, implement `LongestConsecutive(nums []int) int`. Return the length of the longest run of consecutive integers that all appear in `nums`. The order of `nums` does not matter, and duplicates do not count twice.

- `[100, 4, 200, 1, 3, 2]` has the run `1, 2, 3, 4`, so the answer is `4`.
- An empty slice gives `0`.

The run time must be O(n). Sorting is O(n log n), so it is not enough.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/11-lc128-longest-consecutive
```

The tests fail until you implement the function.

## Hints

- Put all the values in a set, so each lookup takes one step.
- A value is the start of a run only when `n-1` is not in the set. Start counting only there.
- From a start, count upward while `n+k` is in the set. Each run is then walked once.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Only the first value of each run starts a count. Every other value is skipped, so each value takes part in at most one walk.
- Walking upward from a start is bounded by the run length, so the total work is O(n) over all runs.
- The set removes duplicates and gives constant-time membership tests.

```go
func LongestConsecutive(nums []int) int {
	set := make(map[int]struct{}, len(nums))
	for _, n := range nums {
		set[n] = struct{}{}
	}
	best := 0
	for n := range set {
		if _, ok := set[n-1]; ok {
			continue
		}
		length := 1
		for _, ok := set[n+length]; ok; _, ok = set[n+length] {
			length++
		}
		best = max(best, length)
	}
	return best
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/11-lc128-longest-consecutive`.

</details>
