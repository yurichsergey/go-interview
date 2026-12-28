# 07 — Sorted keys

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/07-sorted-keys) · [maps.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/07-sorted-keys/maps.go) · [maps_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/07-sorted-keys/maps_test.go)

## Task

In `maps.go`, implement:

- `SortedKeys(m map[string]int) []string` — the keys of `m` in ascending order. For a nil or empty map, return an empty slice that is not `nil`.

Do not change the function signatures.

## Run the tests

```bash
go test ./topics/maps/07-sorted-keys
```

The tests fail until you implement the function.

## Hints

- Ranging over a map gives keys in a random order (see exercise 05). Copy the keys into a slice first.
- `make([]string, 0, len(m))` gives you a slice with room for every key.
- The `sort` package has `sort.Strings` for sorting a slice of strings in place.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The range loop collects every key into `keys`. The order at this point is random, so the slice has to be sorted.
- `sort.Strings` sorts `keys` in place and returns nothing.
- `make` with the length of `m` avoids growing the slice while appending. A nil map has length `0`, so the result is an empty slice.

```go
func SortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/maps/07-sorted-keys`.

</details>
