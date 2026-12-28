# 14 — Group by a key

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/14-group-by) · [maps.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/14-group-by/maps.go) · [maps_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/14-group-by/maps_test.go)

## Task

In `maps.go`, implement:

- `GroupBy(words []string, key func(string) int) map[int][]string` — put each word into the group named by `key(word)`. Words in the same group keep their input order. For a nil or empty slice, return an empty map that is not `nil`.

Do not change the function signatures.

## Run the tests

```bash
go test ./topics/maps/14-group-by
```

The tests fail until you implement the function.

## Hints

- A map from `int` to `[]string` works well. Appending to a missing key's slice works because `groups[k]` is a `nil` slice, and `append` accepts `nil`.
- Call `key(w)` once per word and store the result in a variable.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `groups[k]` for a new group is a `nil` slice. `append` on a `nil` slice allocates a new one, so the first word in a group creates it without a special case.
- Words are visited in input order, so each group keeps its input order.
- The map is made with `make`, so an empty input returns an empty, non-nil map.

```go
func GroupBy(words []string, key func(string) int) map[int][]string {
	groups := make(map[int][]string)
	for _, w := range words {
		k := key(w)
		groups[k] = append(groups[k], w)
	}
	return groups
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/maps/14-group-by`.

</details>
