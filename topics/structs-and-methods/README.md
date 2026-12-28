# Go Structs and Methods — Exercises

20 exercises on structs and methods in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `structs.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [The zero value of a struct](01-zero-value-struct/README.md) | Predict |
| 02 | [Value receivers get a copy](02-value-receiver-copy/README.md) | Predict |
| 03 | [Calling a pointer method on a variable](03-addressable-auto-address/README.md) | Predict |
| 04 | [Comparing structs with ==](04-struct-equality/README.md) | Predict |
| 06 | [Range gives you a copy](06-range-copies-values/README.md) | Predict |
| 09 | [How fmt prints structs](09-printf-verbs/README.md) | Predict |
| 11 | [A bank account with a usable zero value](11-bank-account/README.md) | Implement |
| 12 | [A stack that is ready to use](12-stack-zero-value/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 05 | [A struct copy and the slice inside it](05-struct-copy-shares-slice/README.md) | Predict |
| 07 | [Embedded structs and promoted methods](07-embedded-promotion/README.md) | Predict |
| 08 | [An embedded pointer is shared by copies](08-embedded-pointer-shares/README.md) | Predict |
| 13 | [Functional options](13-functional-options/README.md) | Implement |
| 14 | [A constructor that validates](14-constructor-validation/README.md) | Implement |
| 15 | [Embedding a struct to share its methods](15-embedded-timestamps/README.md) | Implement |
| 16 | [Deduplicate structs with a map](16-dedup-points/README.md) | Implement |
| 18 | [An inventory with a lazy map](18-inventory-zero-value/README.md) | Implement |
| 19 | [Clone a struct that holds a slice](19-team-clone/README.md) | Implement |
| 20 | [A money type with a String method](20-money-string/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 10 | [Method values capture the receiver](10-method-value-binds-receiver/README.md) | Predict |
| 17 | [Matrices are values](17-matrix-value-math/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/structs-and-methods/01-zero-value-struct

# one implement exercise (fails until you fill in structs.go)
go test ./topics/structs-and-methods/11-bank-account

# check the reference solution for an implement exercise
go test -tags solution ./topics/structs-and-methods/11-bank-account

# all implement exercises against your code
go test ./topics/structs-and-methods/...
```
