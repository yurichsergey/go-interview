# 09 — Longest increasing subsequence

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/hard/09-lc300-longest-increasing) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/09-lc300-longest-increasing/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/09-lc300-longest-increasing/leetcode_test.go)

## Task

In `leetcode.go`, implement `LengthOfLIS(nums []int) int`. Return the length of the longest strictly increasing subsequence. A subsequence keeps the original order but may skip values.

- `[10 9 2 5 3 7 101 18]` has the subsequence `2 3 7 18`, so the answer is `4`.
- `[7 7 7]` has length `1`, because the values must strictly increase.

The run time must be O(n log n).

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/hard/09-lc300-longest-increasing
```

The tests fail until you implement the function.

## Hints

- Keep a list `tails`, where `tails[k]` is the smallest value that ends an increasing subsequence of length `k+1`.
- The list stays sorted. For each value, find the first position with a value not less than it, using binary search.
- If that position is the end of the list, the sequence grew. Otherwise replace the value there.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Keeping the smallest possible tail for each length is what makes the greedy replacement correct. A smaller tail can be extended by more values later.
- Replacing a value does not change the length, but it lowers a tail, so later values have more room to extend it.
- The length of `tails` at the end is the answer, even though `tails` is not itself a subsequence.
- Binary search gives O(log n) per value, so the total is O(n log n).

```go
func LengthOfLIS(nums []int) int {
	var tails []int
	for _, x := range nums {
		i := sort.SearchInts(tails, x)
		if i == len(tails) {
			tails = append(tails, x)
		} else {
			tails[i] = x
		}
	}
	return len(tails)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/hard/09-lc300-longest-increasing`.

</details>
