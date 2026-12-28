# 20 — Parse a comma-separated list

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/20-parse-int-list) · [strings.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/20-parse-int-list/strings.go) · [strings_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/20-parse-int-list/strings_test.go)

## Task

A string such as `"1, 2,3"` holds several numbers. In `strings.go`, implement `ParseInts(s string) ([]int, error)`:

- An empty `s` gives `nil` and a `nil` error.
- Split `s` on commas. Trim the spaces around each piece, so `" -5 "` is `-5`.
- If a piece is not a number, return `nil` and an error with the message `item <i>: <strconv error>`, where `i` is the piece's index from `0`. Wrap the `strconv` error with `%w`, so `errors.Is(err, strconv.ErrSyntax)` still works.
- Otherwise return the numbers in order and a `nil` error.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/strings-runes-bytes/20-parse-int-list
```

The tests fail until you implement the function.

## Hints

- `strings.Split(s, ",")` gives the pieces. Remember that an empty string also splits into one empty piece, so handle `""` first.
- `strconv.Atoi(strings.TrimSpace(p))` parses one piece.
- Return on the first bad piece. The index is the loop index from `range`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The empty-string case is handled first, because `strings.Split("", ",")` would otherwise give one piece that fails to parse.
- Each piece is trimmed before parsing, so spaces around the commas do not matter.
- The error names the position of the bad piece and wraps the `strconv` error. A caller can show the user where the problem is, and still check the cause with `errors.Is`.

```go
func ParseInts(s string) ([]int, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for i, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		out = append(out, n)
	}
	return out, nil
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/strings-runes-bytes/20-parse-int-list`.

</details>
