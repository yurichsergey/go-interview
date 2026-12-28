# 14 — Palindromes that ignore punctuation

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/14-palindrome) · [strings.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/14-palindrome/strings.go) · [strings_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/14-palindrome/strings_test.go)

## Task

In `strings.go`, implement `IsPalindrome(s string) bool`. It reports whether `s` reads the same forwards and backwards, with these rules:

- Only letters and digits count. Spaces, punctuation and other symbols are skipped.
- Case does not matter, so `A` and `a` match.
- The empty string, and a string with no letters or digits, are palindromes.

Use `unicode.IsLetter`, `unicode.IsDigit` and `unicode.ToLower`, so the function works for non-ASCII letters too, such as `"héh"`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/strings-runes-bytes/14-palindrome
```

The tests fail until you implement the function.

## Hints

- First build a slice of the wanted characters, lower-cased, and skip the rest.
- Then compare the slice from both ends, the way you would check an array.
- Compare runes with `!=`. Runes are integers, so the comparison is exact.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Filtering first keeps the palindrome check simple. The check is about the remaining characters only.
- `unicode.ToLower` makes the comparison case-insensitive, and it works on any letter.
- The two-pointer loop stops at the first mismatch, so it does not scan the whole string when the answer is `false`.

```go
func IsPalindrome(s string) bool {
	var letters []rune
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			letters = append(letters, unicode.ToLower(r))
		}
	}
	for i, j := 0, len(letters)-1; i < j; i, j = i+1, j-1 {
		if letters[i] != letters[j] {
			return false
		}
	}
	return true
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/strings-runes-bytes/14-palindrome`.

</details>
