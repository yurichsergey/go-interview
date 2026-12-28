# 19 — The Caesar cipher on bytes

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/19-caesar) · [strings.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/19-caesar/strings.go) · [strings_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/19-caesar/strings_test.go)

## Task

The Caesar cipher shifts each letter by a fixed amount. In `strings.go`, implement `Caesar(s string, shift int) string`:

- Shift each ASCII letter by `shift` positions, wrapping around the alphabet. `"xyz"` shifted by `3` is `"abc"`.
- Keep the case. `"Hello, World!"` shifted by `13` is `"Uryyb, Jbeyq!"`.
- Leave every other byte alone. That includes punctuation and non-ASCII characters. `"héllo"` shifted by `1` is `"iémmp"`, with `é` unchanged.
- `shift` can be negative or larger than 26. `-1` and `27` are valid.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/strings-runes-bytes/19-caesar
```

The tests fail until you implement the function.

## Hints

- Reduce the shift to `0..25` first: `((shift % 26) + 26) % 26`. This handles negative values too.
- Work on a `[]byte` copy, change the letters, then return `string(b)`.
- For a lowercase letter, `'a' + (c-'a'+shift)%26` gives the shifted letter. Use the same idea for uppercase with `'A'`.
- A non-ASCII character is several bytes, all at least `0x80`. Those bytes fail the letter checks, so they stay as they are.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The shift is reduced modulo 26 first, so `-1` becomes `25` and `27` becomes `1`. Go's `%` can return a negative result, so adding 26 before the second `%` keeps it in range.
- Working on bytes is safe here, because only ASCII letters change. Every byte of a multi-byte character is `0x80` or more, so it fails the letter checks and is copied unchanged.
- The `byte` arithmetic cannot overflow. `c-'a'` is at most 25 and `shift` is at most 25, so the sum is at most 50.

```go
func Caesar(s string, shift int) string {
	shift = ((shift % 26) + 26) % 26
	b := []byte(s)
	for i, c := range b {
		switch {
		case 'a' <= c && c <= 'z':
			b[i] = 'a' + (c-'a'+byte(shift))%26
		case 'A' <= c && c <= 'Z':
			b[i] = 'A' + (c-'A'+byte(shift))%26
		}
	}
	return string(b)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/strings-runes-bytes/19-caesar`.

</details>
