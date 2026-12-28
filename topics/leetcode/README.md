# LeetCode-style Exercises

Classic interview puzzles, separate from the language topics. Each exercise is an **Implement** task: fill in the stub in `leetcode.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

The exercises are grouped by difficulty. Each folder name includes the LeetCode problem number, so you can compare your solution with the original problem.

## Exercises

### Easy

| # | Exercise | LeetCode | Type |
|---|----------|----------|------|
| 01 | [Two sum](easy/01-lc1-two-sum/README.md) | 1 | Implement |
| 02 | [Remove duplicates from a sorted slice](easy/02-lc26-remove-duplicates/README.md) | 26 | Implement |
| 03 | [Move zeroes to the end](easy/03-lc283-move-zeroes/README.md) | 283 | Implement |
| 04 | [Merge two sorted slices](easy/04-lc88-merge-sorted/README.md) | 88 | Implement |
| 05 | [Contains duplicate](easy/05-lc217-contains-duplicate/README.md) | 217 | Implement |
| 06 | [Valid parentheses](easy/06-lc20-valid-parentheses/README.md) | 20 | Implement |
| 07 | [Best time to buy and sell stock](easy/07-lc121-best-time-to-buy-sell/README.md) | 121 | Implement |
| 08 | [Two sum in a sorted slice](easy/08-lc167-two-sum-sorted/README.md) | 167 | Implement |
| 09 | [Binary search](easy/09-lc704-binary-search/README.md) | 704 | Implement |
| 10 | [Valid anagram](easy/10-lc242-valid-anagram/README.md) | 242 | Implement |
| 11 | [Maximum depth of a binary tree](easy/11-lc104-max-depth-tree/README.md) | 104 | Implement |
| 12 | [Reverse a linked list](easy/12-lc206-reverse-list/README.md) | 206 | Implement |

### Medium

| # | Exercise | LeetCode | Type |
|---|----------|----------|------|
| 01 | [Anagram groups](medium/01-lc49-anagram-groups/README.md) | 49 | Implement |
| 02 | [Rotate a slice in place](medium/02-lc189-rotate/README.md) | 189 | Implement |
| 03 | [Subsets (power set) by backtracking](medium/03-lc78-subsets/README.md) | 78 | Implement |
| 04 | [Maximum subarray (Kadane)](medium/04-lc53-max-subarray/README.md) | 53 | Implement |
| 05 | [Longest substring without repeats](medium/05-lc3-longest-unique-substring/README.md) | 3 | Implement |
| 06 | [Count subarrays with sum k](medium/06-lc560-subarray-sum-equals-k/README.md) | 560 | Implement |
| 07 | [Top k most frequent values](medium/07-lc347-top-k-frequent/README.md) | 347 | Implement |
| 08 | [LRU cache](medium/08-lc146-lru-cache/README.md) | 146 | Implement |
| 09 | [Container with most water](medium/09-lc11-container-most-water/README.md) | 11 | Implement |
| 10 | [Merge intervals](medium/10-lc56-merge-intervals/README.md) | 56 | Implement |
| 11 | [Longest consecutive sequence](medium/11-lc128-longest-consecutive/README.md) | 128 | Implement |
| 12 | [Product of array except self](medium/12-lc238-product-except-self/README.md) | 238 | Implement |
| 13 | [Coin change](medium/13-lc322-coin-change/README.md) | 322 | Implement |
| 14 | [Add two numbers](medium/14-lc2-add-two-numbers/README.md) | 2 | Implement |
| 15 | [Number of islands](medium/15-lc200-number-of-islands/README.md) | 200 | Implement |
| 16 | [Kth largest element](medium/16-lc215-kth-largest/README.md) | 215 | Implement |

### Hard

| # | Exercise | LeetCode | Type |
|---|----------|----------|------|
| 01 | [Sliding window maximum](hard/01-lc239-sliding-window-maximum/README.md) | 239 | Implement |
| 02 | [Median of two sorted arrays](hard/02-lc4-median-two-sorted-arrays/README.md) | 4 | Implement |
| 03 | [Trapping rain water](hard/03-lc42-trapping-rain-water/README.md) | 42 | Implement |
| 04 | [Minimum window substring](hard/04-lc76-minimum-window/README.md) | 76 | Implement |
| 05 | [Binary tree maximum path sum](hard/05-lc124-max-path-sum/README.md) | 124 | Implement |
| 06 | [Reverse nodes in k-groups](hard/06-lc25-reverse-k-group/README.md) | 25 | Implement |
| 07 | [Edit distance](hard/07-lc72-edit-distance/README.md) | 72 | Implement |
| 08 | [Course schedule](hard/08-lc207-course-schedule/README.md) | 207 | Implement |
| 09 | [Longest increasing subsequence](hard/09-lc300-longest-increasing/README.md) | 300 | Implement |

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
