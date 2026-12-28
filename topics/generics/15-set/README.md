# 15 — A generic set

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/15-set) · [generics.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/15-set/generics.go) · [generics_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/15-set/generics_test.go)

## Task

A set holds each value once. In `generics.go`, implement a generic `Set[T comparable]` on top of a map. The stub already declares the struct, which has a single `items` map field.

- `NewSet[T comparable]() *Set[T]` — return an empty set. The map must be created here, because a nil map panics when written to.
- `(s *Set[T]) Add(v T)` — add `v`. Adding a value that is already there changes nothing.
- `(s *Set[T]) Has(v T) bool` — report whether `v` is in the set.
- `(s *Set[T]) Len() int` — return the number of distinct values.

Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/generics/15-set
```

The tests fail until you implement the methods.

## Hints

- Store each value as a key with the value `struct{}{}`. An empty struct uses no memory.
- `Has` can use the two-value form of a map read: `_, ok := s.items[v]`.
- `Len` is `len(s.items)`, because every key is distinct.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The `comparable` constraint is what makes `map[T]` legal, so the set works for any type that can be a map key.
- The map is created in `NewSet`, so the zero value of the struct would not be usable. This is why the constructor exists.
- `struct{}{}` is a zero-size value, so the map stores only the keys. Using `map[T]bool` would also work, but the empty struct states the intent.

```go
func NewSet[T comparable]() *Set[T] {
	return &Set[T]{items: make(map[T]struct{})}
}

func (s *Set[T]) Add(v T) {
	s.items[v] = struct{}{}
}

func (s *Set[T]) Has(v T) bool {
	_, ok := s.items[v]
	return ok
}

func (s *Set[T]) Len() int {
	return len(s.items)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/generics/15-set`.

</details>
