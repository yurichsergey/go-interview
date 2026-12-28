# Go Maps — Exercises

22 exercises on maps in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `maps.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

Exercise 19 is a mix of both: predict what goes wrong with a shared map, then implement a safe version.

LeetCode-style puzzles that use maps (two sum, anagram groups, LRU cache and others) are in their own block, [`topics/leetcode`](../leetcode/README.md).

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [A missing key gives the zero value](01-missing-key-zero-value/README.md) | Predict |
| 02 | [The nil map](02-nil-map/README.md) | Predict |
| 03 | [The comma-ok idiom](03-comma-ok/README.md) | Predict |
| 04 | [delete and len](04-delete-and-len/README.md) | Predict |
| 05 | [Map iteration order](05-iteration-order/README.md) | Predict |
| 06 | [Word count](06-word-count/README.md) | Implement |
| 07 | [Sorted keys](07-sorted-keys/README.md) | Implement |
| 08 | [Has key and get with a default](08-has-key-and-get-default/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 09 | [Passing a map to a function](09-map-passed-to-function/README.md) | Predict |
| 10 | [You cannot change a struct field inside a map](10-struct-value-not-addressable/README.md) | Predict |
| 11 | [Values or pointers in a map](11-pointer-values/README.md) | Predict |
| 12 | [Deleting while you range](12-delete-during-range/README.md) | Predict |
| 13 | [Adding to a map while you range](13-insert-during-range/README.md) | Predict |
| 14 | [Group by a key](14-group-by/README.md) | Implement |
| 15 | [Set operations](15-set-operations/README.md) | Implement |
| 16 | [Merge two maps](16-merge-maps/README.md) | Implement |
| 17 | [Which types can be map keys?](17-struct-and-array-keys/README.md) | Predict |
| 18 | [Interface keys and NaN keys](18-interface-and-nan-keys/README.md) | Predict |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 19 | [Concurrent map writes](19-concurrent-map-access/README.md) | Predict, then implement |
| 20 | [A cache with a mutex, and when to use sync.Map](20-sync-map-vs-mutex/README.md) | Implement |
| 21 | [Generic map helpers and a set](21-generic-keys-values-set/README.md) | Implement |
| 22 | [An inverted index](22-inverted-index/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/maps/01-missing-key-zero-value

# one implement exercise (fails until you fill in maps.go)
go test ./topics/maps/06-word-count

# check the reference solution for an implement exercise
go test -tags solution ./topics/maps/06-word-count

# all implement exercises against your code
go test ./topics/maps/...
```
