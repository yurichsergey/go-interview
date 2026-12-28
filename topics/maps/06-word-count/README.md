# 06 — Word count

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/06-word-count) · [maps.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/06-word-count/maps.go) · [maps_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/06-word-count/maps_test.go)

## Task

In `maps.go`, implement:

- `WordCount(words []string) map[string]int` — how many times each word appears. For a nil or empty slice, return an empty map that is not `nil`.

Do not change the function signatures.

## Run the tests

```bash
go test ./topics/maps/06-word-count
```

The tests fail until you implement the function.

## Hints

- A missing key reads as `0`, so `counts[w]++` works the first time a word appears (see exercise 01).
- Writing to a `nil` map panics (see exercise 02). Create the map with `make` first.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `counts[w]++` reads the current count (`0` for a new word), adds one and stores the result. One line handles both the first and later occurrences.
- `make` returns an empty, non-nil map, so nil or empty input gives `map[]` and no panic.

```go
func WordCount(words []string) map[string]int {
	counts := make(map[string]int)
	for _, w := range words {
		counts[w]++
	}
	return counts
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/maps/06-word-count`.

</details>
