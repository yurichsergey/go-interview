# LeetCode-style Exercises

Classic interview puzzles, separate from the language topics. Each exercise is an **Implement** task: fill in the stub in `leetcode.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

The exercises are grouped by difficulty. Each folder name includes the LeetCode problem number, so you can compare your solution with the original problem.

## Exercises

### Easy

| # | Exercise | LeetCode | Type |
|---|----------|----------|------|
| 01 | [Two sum](easy/01-lc1-two-sum/) | 1 | Implement |
| 02 | [Remove duplicates from a sorted slice](easy/02-lc26-remove-duplicates/) | 26 | Implement |
| 03 | [Move zeroes to the end](easy/03-lc283-move-zeroes/) | 283 | Implement |
| 04 | [Merge two sorted slices](easy/04-lc88-merge-sorted/) | 88 | Implement |

### Medium

| # | Exercise | LeetCode | Type |
|---|----------|----------|------|
| 01 | [Anagram groups](medium/01-lc49-anagram-groups/) | 49 | Implement |
| 02 | [Rotate a slice in place](medium/02-lc189-rotate/) | 189 | Implement |
| 03 | [Subsets (power set) by backtracking](medium/03-lc78-subsets/) | 78 | Implement |
| 04 | [Maximum subarray (Kadane)](medium/04-lc53-max-subarray/) | 53 | Implement |
| 05 | [Longest substring without repeats](medium/05-lc3-longest-unique-substring/) | 3 | Implement |
| 06 | [Count subarrays with sum k](medium/06-lc560-subarray-sum-equals-k/) | 560 | Implement |
| 07 | [Top k most frequent values](medium/07-lc347-top-k-frequent/) | 347 | Implement |
| 08 | [LRU cache](medium/08-lc146-lru-cache/) | 146 | Implement |

### Hard

| # | Exercise | LeetCode | Type |
|---|----------|----------|------|
| 01 | [Sliding window maximum](hard/01-lc239-sliding-window-maximum/) | 239 | Implement |

## Running

From the repository root:

```bash
# one exercise (fails until you fill in leetcode.go)
go test ./topics/leetcode/easy/01-lc1-two-sum

# check the reference solution
go test -tags solution ./topics/leetcode/easy/01-lc1-two-sum

# everything in the block against your code
go test ./topics/leetcode/...
```
