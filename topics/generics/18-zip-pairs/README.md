# 18 — Zip two slices of different types

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/18-zip-pairs) · [generics.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/18-zip-pairs/generics.go) · [generics_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/18-zip-pairs/generics_test.go)

## Task

`Pair[A, B]` holds one value of each type. In `generics.go`, implement `Zip[A, B any](as []A, bs []B) []Pair[A, B]`:

- Pair the elements at the same position, so `as[0]` goes with `bs[0]`.
- Stop at the shorter slice. If one slice has extra elements, drop them.
- Return an empty slice when either input is empty.

Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/generics/18-zip-pairs
```

The tests fail until you implement the function.

## Hints

- `min(len(as), len(bs))` gives the number of pairs (`min` is built in since Go 1.21).
- Use `for i := range n`, which loops `0..n-1`.
- Build each pair with a composite literal, `Pair[A, B]{First: ..., Second: ...}`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Both type parameters are used for the element types. The inputs can be different types, which is why `Zip` needs two parameters.
- The count is the smaller length, so indexing never goes past the end of either slice.
- `make` with the count as the capacity allocates the result once.

```go
func Zip[A, B any](as []A, bs []B) []Pair[A, B] {
	n := min(len(as), len(bs))
	out := make([]Pair[A, B], 0, n)
	for i := range n {
		out = append(out, Pair[A, B]{First: as[i], Second: bs[i]})
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/generics/18-zip-pairs`.

</details>
