# Go Generics — Exercises

20 exercises on generics in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `generics.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

The exercises use Go 1.22 and the standard `cmp` and `slices` packages.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [Type parameters are inferred from the arguments](01-type-param-inference/) | Predict |
| 02 | [The zero value of a type parameter](02-zero-value-generic/) | Predict |
| 04 | [A constraint that allows +](04-number-sum/) | Predict |
| 11 | [The smallest value of any ordered type](11-min-of/) | Implement |
| 12 | [A generic Filter](12-filter/) | Implement |
| 17 | [Sum any number type](17-sum-number/) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 03 | [comparable and map keys](03-comparable-count/) | Predict |
| 05 | [A type switch on a type parameter](05-type-switch-on-param/) | Predict |
| 06 | [A generic stack and the zero value](06-generic-stack-pop/) | Predict |
| 07 | [The ~ in a constraint accepts named types](07-tilde-named-type/) | Predict |
| 08 | [When to write the type argument](08-explicit-instantiation/) | Predict |
| 09 | [Generic functions as values](09-generic-func-value/) | Predict |
| 13 | [Reduce with two type parameters](13-reduce/) | Implement |
| 14 | [Sorted keys of any ordered key type](14-sorted-keys/) | Implement |
| 15 | [A generic set](15-set/) | Implement |
| 16 | [A generic FIFO queue](16-queue/) | Implement |
| 18 | [Zip two slices of different types](18-zip-pairs/) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 10 | [any satisfies comparable, but comparing can panic](10-any-compare-panic/) | Predict |
| 19 | [A generic linked list](19-generic-list/) | Implement |
| 20 | [A generic memoizer](20-memoize/) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/generics/01-type-param-inference

# one implement exercise (fails until you fill in generics.go)
go test ./topics/generics/11-min-of

# check the reference solution for an implement exercise
go test -tags solution ./topics/generics/11-min-of

# all implement exercises against your code
go test ./topics/generics/...
```
