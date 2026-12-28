# Go Structs and Methods — Exercises

20 exercises on structs and methods in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `structs.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [The zero value of a struct](01-zero-value-struct/) | Predict |
| 02 | [Value receivers get a copy](02-value-receiver-copy/) | Predict |
| 03 | [Calling a pointer method on a variable](03-addressable-auto-address/) | Predict |
| 04 | [Comparing structs with ==](04-struct-equality/) | Predict |
| 06 | [Range gives you a copy](06-range-copies-values/) | Predict |
| 09 | [How fmt prints structs](09-printf-verbs/) | Predict |
| 11 | [A bank account with a usable zero value](11-bank-account/) | Implement |
| 12 | [A stack that is ready to use](12-stack-zero-value/) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 05 | [A struct copy and the slice inside it](05-struct-copy-shares-slice/) | Predict |
| 07 | [Embedded structs and promoted methods](07-embedded-promotion/) | Predict |
| 08 | [An embedded pointer is shared by copies](08-embedded-pointer-shares/) | Predict |
| 13 | [Functional options](13-functional-options/) | Implement |
| 14 | [A constructor that validates](14-constructor-validation/) | Implement |
| 15 | [Embedding a struct to share its methods](15-embedded-timestamps/) | Implement |
| 16 | [Deduplicate structs with a map](16-dedup-points/) | Implement |
| 18 | [An inventory with a lazy map](18-inventory-zero-value/) | Implement |
| 19 | [Clone a struct that holds a slice](19-team-clone/) | Implement |
| 20 | [A money type with a String method](20-money-string/) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 10 | [Method values capture the receiver](10-method-value-binds-receiver/) | Predict |
| 17 | [Matrices are values](17-matrix-value-math/) | Implement |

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
