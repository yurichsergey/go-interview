# 14 — Sorted keys of any ordered key type

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/14-sorted-keys) · [generics.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/14-sorted-keys/generics.go) · [generics_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/14-sorted-keys/generics_test.go)

## Task

Maps have no order, so printing one can give a different order each time. In `generics.go`, implement `SortedKeys[K cmp.Ordered, V any](m map[K]V) []K`. It returns the keys of `m` in ascending order.

- A nil or empty map gives an empty slice.
- The value type `V` can be anything, so the function ignores the values.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/generics/14-sorted-keys
```

The tests fail until you implement the function.

## Hints

- Collect the keys in a slice. A `for k := range m` loop does that.
- The `slices` package has `slices.Sort`, which sorts any `cmp.Ordered` slice in place.
- Create the slice with `make([]K, 0, len(m))` so it is never `nil` when the map is empty.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `range` over a map gives the keys in a random order, so sorting is what makes the result stable.
- `slices.Sort` works for any `cmp.Ordered` type, so the same code handles strings and numbers.
- `V any` means the function never looks at the values. Constraining only `K` is enough.

```go
func SortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/generics/14-sorted-keys`.

</details>
