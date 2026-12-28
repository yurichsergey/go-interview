# 15 — Set operations with maps

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/15-set-operations) · [maps.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/15-set-operations/maps.go) · [maps_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/15-set-operations/maps_test.go)

## Task

A set of ints can be a `map[int]struct{}`. The empty struct takes no memory, so only the keys matter. In `maps.go`, implement:

- `Union(a, b map[int]struct{}) map[int]struct{}` — a new set with every element of `a` or `b`.
- `Intersect(a, b map[int]struct{}) map[int]struct{}` — a new set with the elements in both `a` and `b`.
- `Diff(a, b map[int]struct{}) map[int]struct{}` — a new set with the elements in `a` that are not in `b`.

Return new maps. Do not change the inputs. A `nil` input counts as an empty set, and each result must be non-nil.

Do not change the function signatures.

## Run the tests

```bash
go test ./topics/maps/15-set-operations
```

The tests fail until you implement the functions.

## Hints

- Membership is `_, ok := b[k]`. The value is always `struct{}{}`, so you only read the `ok`.
- `make` gives you a new map. Writing into `a` or `b` would break the "do not change the inputs" rule.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each operation is one or two loops over a map with a membership check. Ranging over a `nil` map runs zero times, so nil inputs need no special case.
- `Union` copies both sets into a new map. Because a set has no duplicates, writing the same key twice is harmless.
- `Intersect` keeps the keys of `a` that `b` also has. `Diff` keeps the keys of `a` that `b` does not have.
- `struct{}{}` is the zero-size value. It is the idiomatic way to store a set in a map, because it adds no memory per entry.

```go
func Union(a, b map[int]struct{}) map[int]struct{} {
	out := make(map[int]struct{}, len(a)+len(b))
	for k := range a {
		out[k] = struct{}{}
	}
	for k := range b {
		out[k] = struct{}{}
	}
	return out
}

func Intersect(a, b map[int]struct{}) map[int]struct{} {
	out := make(map[int]struct{})
	for k := range a {
		if _, ok := b[k]; ok {
			out[k] = struct{}{}
		}
	}
	return out
}

func Diff(a, b map[int]struct{}) map[int]struct{} {
	out := make(map[int]struct{})
	for k := range a {
		if _, ok := b[k]; !ok {
			out[k] = struct{}{}
		}
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/maps/15-set-operations`.

</details>
