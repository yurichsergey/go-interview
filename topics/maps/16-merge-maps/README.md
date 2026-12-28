# 16 — Merge two maps

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/16-merge-maps) · [maps.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/16-merge-maps/maps.go) · [maps_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/16-merge-maps/maps_test.go)

## Task

In `maps.go`, implement:

- `Merge(a, b map[string]int) map[string]int` — a new map with the entries of `a` and `b`. When a key is in both, the value from `b` wins. Do not change `a` or `b`. Treat a `nil` input as empty.

Do not change the function signature.

## Run the tests

```bash
go test ./topics/maps/16-merge-maps
```

The tests fail until you implement the function.

## Hints

- Start with a new map and copy `a` into it, then copy `b` over it. Copying in that order makes `b` win.
- Assigning a map to a new variable does not copy it. Both names point to the same map, so the result must be a fresh `make`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The result is a new map, so writing to it cannot change `a` or `b`. `TestMergeReturnsNewMap` checks this.
- Copying `b` after `a` means that for a key in both, `b`'s value is written last and wins.
- Ranging over a `nil` map runs zero times, so nil inputs need no special case.
- `return a` or `out := a` would return the same map and change the caller's data. That is the aliasing mistake the last test catches.

```go
func Merge(a, b map[string]int) map[string]int {
	out := make(map[string]int, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/maps/16-merge-maps`.

</details>
