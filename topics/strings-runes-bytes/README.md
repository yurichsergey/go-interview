# Go Strings, Runes and Bytes — Exercises

20 exercises on strings in Go, from easy to medium. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `strings.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [len counts bytes, not characters](01-len-bytes-not-runes/README.md) | Predict |
| 02 | [range over a string gives byte indexes](02-range-string-runes/README.md) | Predict |
| 03 | [byte and rune are different types](03-byte-and-rune-types/README.md) | Predict |
| 04 | [Converting to []byte copies the string](04-string-immutable-copy/README.md) | Predict |
| 05 | [strings.Builder and byte counts](05-builder-counts-bytes/README.md) | Predict |
| 06 | [Split keeps empty pieces, Fields does not](06-split-vs-fields/README.md) | Predict |
| 07 | [What strconv errors say](07-atoi-error-message/README.md) | Predict |
| 11 | [Reverse a string by characters](11-reverse-runes/README.md) | Implement |
| 12 | [Capitalise each word, character-aware](12-title-words/README.md) | Implement |
| 15 | [Repeat a string with a builder](15-repeat-builder/README.md) | Implement |
| 16 | [Parse key=value lines](16-parse-kv/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 08 | [Invalid UTF-8 becomes U+FFFD](08-invalid-utf8-range/README.md) | Predict |
| 09 | [Comparing strings](09-fold-and-compare/README.md) | Predict |
| 10 | [Byte offsets and rune counts](10-count-bytes-runes/README.md) | Predict |
| 13 | [Truncate without breaking a character](13-truncate-runes/README.md) | Implement |
| 14 | [Palindromes that ignore punctuation](14-palindrome/README.md) | Implement |
| 17 | [Count bytes in a string](17-byte-counts/README.md) | Implement |
| 18 | [Count characters, not bytes](18-rune-counts/README.md) | Implement |
| 19 | [The Caesar cipher on bytes](19-caesar/README.md) | Implement |
| 20 | [Parse a comma-separated list](20-parse-int-list/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/strings-runes-bytes/01-len-bytes-not-runes

# one implement exercise (fails until you fill in strings.go)
go test ./topics/strings-runes-bytes/11-reverse-runes

# check the reference solution for an implement exercise
go test -tags solution ./topics/strings-runes-bytes/11-reverse-runes

# all implement exercises against your code
go test ./topics/strings-runes-bytes/...
```
