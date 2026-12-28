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
| 01 | [Type parameters are inferred from the arguments](01-type-param-inference/README.md) | Predict |
| 02 | [The zero value of a type parameter](02-zero-value-generic/README.md) | Predict |
| 04 | [A constraint that allows +](04-number-sum/README.md) | Predict |
| 11 | [The smallest value of any ordered type](11-min-of/README.md) | Implement |
| 12 | [A generic Filter](12-filter/README.md) | Implement |
| 17 | [Sum any number type](17-sum-number/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 03 | [comparable and map keys](03-comparable-count/README.md) | Predict |
| 05 | [A type switch on a type parameter](05-type-switch-on-param/README.md) | Predict |
| 06 | [A generic stack and the zero value](06-generic-stack-pop/README.md) | Predict |
| 07 | [The ~ in a constraint accepts named types](07-tilde-named-type/README.md) | Predict |
| 08 | [When to write the type argument](08-explicit-instantiation/README.md) | Predict |
| 09 | [Generic functions as values](09-generic-func-value/README.md) | Predict |
| 13 | [Reduce with two type parameters](13-reduce/README.md) | Implement |
| 14 | [Sorted keys of any ordered key type](14-sorted-keys/README.md) | Implement |
| 15 | [A generic set](15-set/README.md) | Implement |
| 16 | [A generic FIFO queue](16-queue/README.md) | Implement |
| 18 | [Zip two slices of different types](18-zip-pairs/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 10 | [any satisfies comparable, but comparing can panic](10-any-compare-panic/README.md) | Predict |
| 19 | [A generic linked list](19-generic-list/README.md) | Implement |
| 20 | [A generic memoizer](20-memoize/README.md) | Implement |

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
