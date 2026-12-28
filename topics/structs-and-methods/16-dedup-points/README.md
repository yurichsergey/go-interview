# 16 — Deduplicate structs with a map

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/16-dedup-points) · [structs.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/16-dedup-points/structs.go) · [structs_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/16-dedup-points/structs_test.go)

## Task

In `structs.go`, implement:

- `(p Point) Equal(q Point) bool` — report whether `p` and `q` have the same `X` and `Y`.
- `Dedup(pts []Point) []Point` — return the points without repeats. Keep the first occurrence of each point, in the original order. `Dedup` of `nil` returns an empty result.

Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/structs-and-methods/16-dedup-points
```

The tests fail until you implement the functions.

## Hints

- A struct whose fields are all comparable can be a map key, so `map[Point]bool` works.
- `Equal` can be one comparison: `p == q`.
- For `Dedup`, check the map before you append. Append only when the point is new.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Point` has only `int` fields, so it is comparable. `==` compares both fields, and a map can use the whole struct as its key.
- `Dedup` uses a `seen` map. The first time it sees a point, it records the point and appends it. Later copies are skipped, which keeps the first occurrence and the order.
- A struct with a slice, map or function field is not comparable, so it cannot be a map key. Use a key built from comparable fields in that case.

```go
func (p Point) Equal(q Point) bool {
	return p == q
}

func Dedup(pts []Point) []Point {
	seen := make(map[Point]bool, len(pts))
	var out []Point
	for _, p := range pts {
		if seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/structs-and-methods/16-dedup-points`.

</details>
