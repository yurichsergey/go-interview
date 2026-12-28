# 18 — Count characters, not bytes

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/18-rune-counts) · [strings.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/18-rune-counts/strings.go) · [strings_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/18-rune-counts/strings_test.go)

## Task

Exercise 17 counted bytes. Counting characters needs a `range` over the string. In `strings.go`, implement `RuneCounts(s string) map[rune]int`. It returns how many times each character occurs in `s`.

- `"héé"` gives `h: 1` and `é: 2`. The `é` is one character, even though it takes two bytes.
- `RuneCounts("")` returns an empty map, not `nil`. Callers can then write to the result without checking first.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/strings-runes-bytes/18-rune-counts
```

The tests fail until you implement the function.

## Hints

- `for _, r := range s` gives the characters. Ignore the index.
- Create the map with `make`, so it is not `nil` even when `s` is empty. Writing to a nil map panics.
- `counts[r]++` works for a missing key, because the zero value is `0`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `range` over a string yields each character as a `rune`, so `é` is one key.
- `make` creates an empty, usable map. The map is returned even when the string is empty, so the caller never sees `nil`.
- The `++` on a missing key works because the map's zero value for an `int` is `0`.

```go
func RuneCounts(s string) map[rune]int {
	counts := make(map[rune]int)
	for _, r := range s {
		counts[r]++
	}
	return counts
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/strings-runes-bytes/18-rune-counts`.

</details>
