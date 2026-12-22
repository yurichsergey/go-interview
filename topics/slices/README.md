# Go Slices — Exercises

28 exercises on slices in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `slices.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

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
| 17 | [Remove duplicates from a sorted slice](17-dedup-sorted/README.md) | Implement |
| 18 | [Building a 2D slice: the shared-row bug](18-matrix-shared-row/README.md) | Predict |
| 19 | [Loop variables and closures](19-loop-variable-capture/README.md) | Predict |
| 20 | [Rotate a slice in place](20-rotate/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 21 | [The sub-slice that keeps a huge array alive](21-header-memory-leak/README.md) | Implement |
| 22 | [Split a slice into chunks](22-chunk/README.md) | Implement |
| 23 | [Merge two sorted slices](23-merge-sorted/README.md) | Implement |
| 24 | [A generic stack that does not leak](24-generic-stack/README.md) | Implement |
| 25 | [Generic Map, Filter and Reduce](25-generic-map-filter-reduce/README.md) | Implement |
| 26 | [Subsets (power set) by backtracking](26-subsets/README.md) | Implement |
| 27 | [Move zeroes to the end](27-move-zeroes/README.md) | Implement |
| 28 | [Maximum subarray and sliding-window maximum](28-max-subarray-and-sliding-window/README.md) | Implement |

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
