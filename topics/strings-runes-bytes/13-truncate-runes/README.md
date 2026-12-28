# 13 — Truncate without breaking a character

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/13-truncate-runes) · [strings.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/13-truncate-runes/strings.go) · [strings_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/13-truncate-runes/strings_test.go)

## Task

A field with a limit of `n` characters must not cut a character in half. In `strings.go`, implement `Truncate(s string, n int) string`:

- Return the first `n` characters, counted in runes.
- If `n` is `0` or less, return `""`.
- If `s` has `n` characters or fewer, return `s` unchanged.

`Truncate("héllo", 2)` is `"hé"`, not a string with half of `é`. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/strings-runes-bytes/13-truncate-runes
```

The tests fail until you implement the function.

## Hints

- `for i := range s` visits the byte index where each character starts. Count the characters as you go.
- When you have counted `n` characters and reach another one, the index `i` is the byte offset where the cut goes: `s[:i]`.
- If the loop finishes, the string has `n` characters or fewer, so return `s`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `range` over a string gives the byte index at the start of each character. That index is always a safe place to slice, because it is never inside a multi-byte character.
- The count tells you when to stop. The moment you reach character number `n + 1`, the index `i` is where the first `n` characters end.
- You can also convert to `[]rune` and slice that, which is simpler to read. The version above avoids the allocation of a rune slice.

```go
func Truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i]
		}
		count++
	}
	return s
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/strings-runes-bytes/13-truncate-runes`.

</details>
