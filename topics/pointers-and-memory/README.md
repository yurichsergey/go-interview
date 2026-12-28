# Go Pointers and Memory — Exercises

20 exercises on pointers, slices, arrays and memory layout in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `memory.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

The memory-layout exercises (08 and 09) print sizes on a 64-bit platform.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [A pointer to a local variable](01-pointer-to-local/README.md) | Predict |
| 02 | [new, make and the zero value](02-new-vs-make/README.md) | Predict |
| 06 | [Arrays are copied when passed by value](06-array-value-vs-pointer/README.md) | Predict |
| 09 | [The size of common types](09-sizes-of-types/README.md) | Predict |
| 10 | [Pointers are equal only when they point to the same thing](10-pointer-equality/README.md) | Predict |
| 11 | [Swap the values behind two pointers](11-swap-through-pointers/README.md) | Implement |
| 19 | [The first pointer that is not nil](19-first-non-nil/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 03 | [A nil pointer dereference panics](03-nil-pointer-recover/README.md) | Predict |
| 04 | [Two appends to one slice share the array](04-append-shares-array/README.md) | Predict |
| 05 | [When append copies to a new array](05-append-reallocates/README.md) | Predict |
| 07 | [Taking the address of a loop variable](07-range-variable-per-iteration/README.md) | Predict |
| 08 | [Struct padding and field order](08-struct-padding/README.md) | Predict |
| 15 | [Filter a slice without allocating](15-filter-in-place/README.md) | Implement |
| 16 | [Concatenate into a fresh array](16-concat-fresh/README.md) | Implement |
| 18 | [A method that works on a nil pointer](18-nil-safe-len/README.md) | Implement |
| 20 | [A pointer into a slice element](20-last-element-pointer/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 12 | [Reverse a linked list in place](12-reverse-list/README.md) | Implement |
| 13 | [Detect a loop with two pointers](13-has-cycle/README.md) | Implement |
| 14 | [A binary search tree with pointers](14-tree-insert/README.md) | Implement |
| 17 | [Deep-copy a linked list](17-clone-list/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/pointers-and-memory/01-pointer-to-local

# one implement exercise (fails until you fill in memory.go)
go test ./topics/pointers-and-memory/11-swap-through-pointers

# check the reference solution for an implement exercise
go test -tags solution ./topics/pointers-and-memory/11-swap-through-pointers

# all implement exercises against your code
go test ./topics/pointers-and-memory/...
```
