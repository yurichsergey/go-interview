# 21 — Generic map helpers and a set

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/21-generic-keys-values-set) · [maps.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/21-generic-keys-values-set/maps.go) · [maps_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/21-generic-keys-values-set/maps_test.go)

## Task

Write generic helpers that work on any map, and a generic set type. In `maps.go`, implement:

- `Keys[K comparable, V any](m map[K]V) []K` — the keys of `m`, in any order. For a `nil` map, return an empty slice that is not `nil`.
- `Values[K comparable, V any](m map[K]V) []V` — the values of `m`, in any order. For a `nil` map, return an empty slice that is not `nil`.
- `type Set[T comparable] map[T]struct{}` with:
  - `NewSet[T comparable](items ...T) Set[T]` — a new set holding `items`. Duplicates are fine.
  - `(Set[T]) Add(v T)`, `(Set[T]) Has(v T) bool` and `(Set[T]) Len() int`.

Do not change the function signatures or the type definition.

## Run the tests

```bash
go test ./topics/maps/21-generic-keys-values-set
```

The tests fail until you implement the functions and methods.

## Hints

- The constraint `comparable` is needed for `K` and `T` because map keys must be comparable. `V` can be any type.
- `make([]K, 0, len(m))` creates a slice with room for every key. `make` never returns `nil`.
- A `Set` is a map, so `Len` is `len(s)`, and `Has` is the comma-ok lookup from exercise 03.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Generic functions over maps only need `K comparable`, because the map type already requires it. `V any` has no restriction.
- Map iteration order is random, so `Keys` and `Values` return items in no fixed order. Tests sort the results before comparing.
- `NewSet` makes the map with the right capacity and stores each item. Duplicate items write the same key again, so the set has no repeats.
- A `Set` value is a map, so a method with a value receiver can still `Add`. The receiver shares the underlying map. A `nil` `Set` has no map to write to, which is why `NewSet` must be used.

```go
func Keys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func Values[K comparable, V any](m map[K]V) []V {
	vals := make([]V, 0, len(m))
	for _, v := range m {
		vals = append(vals, v)
	}
	return vals
}

type Set[T comparable] map[T]struct{}

func NewSet[T comparable](items ...T) Set[T] {
	s := make(Set[T], len(items))
	for _, v := range items {
		s[v] = struct{}{}
	}
	return s
}

func (s Set[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s Set[T]) Has(v T) bool {
	_, ok := s[v]
	return ok
}

func (s Set[T]) Len() int {
	return len(s)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/maps/21-generic-keys-values-set`.

</details>
