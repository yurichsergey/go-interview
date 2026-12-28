# Go Interfaces — Exercises

25 exercises on interfaces in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `interfaces.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [A type satisfies an interface implicitly](01-satisfy-implicitly/README.md) | Predict |
| 02 | [An interface holds a copy of a value](02-interface-holds-a-copy/README.md) | Predict |
| 03 | [Shape area](03-shape-area/README.md) | Implement |
| 04 | [`any` holds any type](04-any-and-type-names/README.md) | Predict |
| 05 | [Join Stringers](05-stringer-join/README.md) | Implement |
| 06 | [Describe with a type switch](06-describe-with-type-switch/README.md) | Implement |
| 07 | [Comparing interface values](07-comparing-interfaces/README.md) | Predict |
| 08 | [Promoted methods and copies](08-promoted-methods/README.md) | Predict |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 09 | [The typed nil in an error](09-typed-nil-error/README.md) | Predict |
| 10 | [Return an untyped nil](10-return-untyped-nil/README.md) | Implement |
| 11 | [Method sets: value and pointer receivers](11-method-sets/README.md) | Predict |
| 12 | [A nil embedded interface](12-nil-embedded-interface/README.md) | Predict |
| 13 | [A counting writer](13-counting-writer/README.md) | Implement |
| 14 | [Sort with sort.Interface](14-sort-by-age/README.md) | Implement |
| 15 | [Type assertions: comma-ok and panic](15-type-assertion/README.md) | Predict |
| 16 | [Flatten nested values](16-flatten-any/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 17 | [Handler middleware](17-handler-middleware/README.md) | Implement |
| 18 | [Inject a clock](18-clock-injection/README.md) | Implement |
| 19 | [Describe an error with errors.As](19-errors-as-describe/README.md) | Implement |
| 20 | [Method shadowing and embedding](20-method-shadowing/README.md) | Predict |
| 21 | [A plugin registry](21-plugin-registry/README.md) | Implement |
| 22 | [Evaluate an expression tree](22-expression-eval/README.md) | Implement |
| 23 | [An io.Reader wrapper](23-upper-reader/README.md) | Implement |
| 24 | [Interface equality and map keys](24-pointer-identity/README.md) | Predict |
| 25 | [Notify everyone and join the errors](25-notify-all-errors/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/interfaces/01-satisfy-implicitly

# one implement exercise (fails until you fill in interfaces.go)
go test ./topics/interfaces/03-shape-area

# check the reference solution for an implement exercise
go test -tags solution ./topics/interfaces/03-shape-area

# all implement exercises against your code
go test ./topics/interfaces/...
```
