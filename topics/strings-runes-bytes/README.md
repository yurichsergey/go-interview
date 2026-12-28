# Go Strings, Runes and Bytes — Exercises

20 exercises on strings in Go, from easy to medium. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `strings.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [len counts bytes, not characters](01-len-bytes-not-runes/) | Predict |
| 02 | [range over a string gives byte indexes](02-range-string-runes/) | Predict |
| 03 | [byte and rune are different types](03-byte-and-rune-types/) | Predict |
| 04 | [Converting to []byte copies the string](04-string-immutable-copy/) | Predict |
| 05 | [strings.Builder and byte counts](05-builder-counts-bytes/) | Predict |
| 06 | [Split keeps empty pieces, Fields does not](06-split-vs-fields/) | Predict |
| 07 | [What strconv errors say](07-atoi-error-message/) | Predict |
| 11 | [Reverse a string by characters](11-reverse-runes/) | Implement |
| 12 | [Capitalise each word, character-aware](12-title-words/) | Implement |
| 15 | [Repeat a string with a builder](15-repeat-builder/) | Implement |
| 16 | [Parse key=value lines](16-parse-kv/) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 08 | [Invalid UTF-8 becomes U+FFFD](08-invalid-utf8-range/) | Predict |
| 09 | [Comparing strings](09-fold-and-compare/) | Predict |
| 10 | [Byte offsets and rune counts](10-count-bytes-runes/) | Predict |
| 13 | [Truncate without breaking a character](13-truncate-runes/) | Implement |
| 14 | [Palindromes that ignore punctuation](14-palindrome/) | Implement |
| 17 | [Count bytes in a string](17-byte-counts/) | Implement |
| 18 | [Count characters, not bytes](18-rune-counts/) | Implement |
| 19 | [The Caesar cipher on bytes](19-caesar/) | Implement |
| 20 | [Parse a comma-separated list](20-parse-int-list/) | Implement |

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
