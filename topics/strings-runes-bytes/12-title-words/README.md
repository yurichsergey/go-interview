# 12 — Capitalise each word, character-aware

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/12-title-words) · [strings.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/12-title-words/strings.go) · [strings_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/12-title-words/strings_test.go)

## Task

In `strings.go`, implement `TitleWords(s string) string`. It upper-cases the first letter of each word and leaves the rest of each word alone.

- Words are separated by single spaces. `strings.Split(s, " ")` keeps any empty piece, so `"go  is"` (two spaces) stays `"Go  Is"`.
- The first character can be multi-byte, so use the first rune, not the first byte. `"élan vital"` becomes `"Élan Vital"`.
- Only the first letter changes. `"hELLO wORLD"` becomes `"HELLO WORLD"`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/strings-runes-bytes/12-title-words
```

The tests fail until you implement the function.

## Hints

- Split on `" "` and join with `" "`. This keeps the empty pieces, so the spacing survives.
- `utf8.DecodeRuneInString(w)` returns the first rune and how many bytes it takes.
- `unicode.ToUpper` works on a rune. Join the upper-cased rune with the rest of the word, `w[size:]`.
- Skip the empty pieces, because they have no first rune.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `utf8.DecodeRuneInString` gives the first character and its byte width. Using the width, `w[size:]` is the rest of the word, whatever the first character was.
- `unicode.ToUpper` handles non-ASCII letters, so `é` becomes `É`. ASCII-only code such as `w[0] - 32` would break on `é`.
- Splitting on a single space and joining with one keeps the empty pieces, so double spaces come back exactly.

```go
func TitleWords(s string) string {
	words := strings.Split(s, " ")
	for i, w := range words {
		if w == "" {
			continue
		}
		r, size := utf8.DecodeRuneInString(w)
		words[i] = string(unicode.ToUpper(r)) + w[size:]
	}
	return strings.Join(words, " ")
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/strings-runes-bytes/12-title-words`.

</details>
