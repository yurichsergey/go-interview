# Go Slices — Exercises

22 exercises on slices in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `slices.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

LeetCode-style puzzles are in their own block, [`topics/leetcode`](../leetcode/README.md).

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [len and cap](01-len-and-cap/README.md) | Predict |
| 02 | [nil slice vs empty slice](02-nil-vs-empty/README.md) | Predict |
| 03 | [Slice expressions and their len / cap](03-slice-expressions/README.md) | Predict |
| 04 | [range copies the value](04-range-copies-values/README.md) | Predict |
| 05 | [When does append reallocate?](05-append-growth/README.md) | Predict |
| 06 | [Sum and Max](06-sum-and-max/README.md) | Implement |
| 07 | [Reverse a slice in place](07-reverse-in-place/README.md) | Implement |
| 08 | [Contains and IndexOf](08-contains-and-index/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 09 | [Sub-slices share the backing array](09-shared-backing-array/README.md) | Predict |
| 10 | [append on a sub-slice overwrites the parent](10-append-overwrites-parent/README.md) | Predict |
| 11 | [Full slice expression s[low:high:max]](11-full-slice-expression/README.md) | Predict |
| 12 | [copy semantics](12-copy-semantics/README.md) | Predict |
| 13 | [Passing a slice to a function](13-pass-slice-to-function/README.md) | Predict |
| 14 | [Remove an element at an index](14-remove-at/README.md) | Implement |
| 15 | [Insert an element at an index](15-insert-at/README.md) | Implement |
| 16 | [Filter in place](16-filter-in-place/README.md) | Implement |
| 17 | [Building a 2D slice: the shared-row bug](17-matrix-shared-row/README.md) | Predict |
| 18 | [Loop variables and closures](18-loop-variable-capture/README.md) | Predict |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 19 | [The sub-slice that keeps a huge array alive](19-header-memory-leak/README.md) | Implement |
| 20 | [Split a slice into chunks](20-chunk/README.md) | Implement |
| 21 | [A generic stack that does not leak](21-generic-stack/README.md) | Implement |
| 22 | [Generic Map, Filter and Reduce](22-generic-map-filter-reduce/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/slices/01-len-and-cap

# one implement exercise (fails until you fill in slices.go)
go test ./topics/slices/06-sum-and-max

# check the reference solution for an implement exercise
go test -tags solution ./topics/slices/06-sum-and-max

# all implement exercises against your code
go test ./topics/slices/...
```
