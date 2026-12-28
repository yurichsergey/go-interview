# 17 — Count bytes in a string

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/17-byte-counts) · [strings.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/17-byte-counts/strings.go) · [strings_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/17-byte-counts/strings_test.go)

## Task

A string is a sequence of bytes, so a byte count is a natural frequency table. In `strings.go`, implement `ByteCounts(s string) [256]int`. Element `b` of the result is how many bytes in `s` equal `b`.

- `ByteCounts("")` is all zeros.
- `ByteCounts("aab")` has `2` at index `'a'`, `1` at index `'b'`, and zero elsewhere.
- `"é"` is two bytes, `0xC3` and `0xA9`, so each of those indexes has `1`. Count bytes, not characters.

Return an array, not a slice, so the result is a value that the caller can copy. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/strings-runes-bytes/17-byte-counts
```

The tests fail until you implement the function.

## Hints

- A `[256]int` array has one slot for each possible byte value. Index it with the byte.
- Loop over the bytes with `for i := range len(s)`, or read `s[i]` directly. Do not use `range` over the string, because that yields runes.
- `counts[s[i]]++` is the whole loop body.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Indexing a string gives its bytes, and a byte value is always in `0..255`, so it fits the array exactly.
- Ranging over the string would decode runes, so `é` would count once at its code point instead of as two bytes. Indexing by byte is what this exercise measures.
- Returning an array makes the result a value. The caller can keep it, compare it with `==`, or copy it without sharing memory.

```go
func ByteCounts(s string) [256]int {
	var counts [256]int
	for i := range len(s) {
		counts[s[i]]++
	}
	return counts
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/strings-runes-bytes/17-byte-counts`.

</details>
