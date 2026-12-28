# 01 — len counts bytes, not characters

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/01-len-bytes-not-runes) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/01-len-bytes-not-runes/main.go)

## Question

```go
func main() {
	s := "héllo"
	fmt.Println(len(s), utf8.RuneCountInString(s))
	fmt.Println(s[1], s[2])
}
```

Predict the two lines. `é` is one character, but how many bytes does it take in UTF-8? What are the two bytes at positions 1 and 2?

Run it: `go run ./topics/strings-runes-bytes/01-len-bytes-not-runes`

<details markdown="1">
<summary>Answer</summary>

```text
6 5
195 169
```

**Explanation**

- `len` on a string returns the number of bytes. `é` (U+00E9) takes two bytes in UTF-8, so `"héllo"` is 6 bytes long.
- `utf8.RuneCountInString` counts characters (runes). The same string has 5 runes.
- Indexing a string gives a byte, not a character. `s[1]` is the first byte of `é`, which is `0xC3`, or `195`. `s[2]` is the second byte, `0xA9`, or `169`.
- To work with characters, convert to `[]rune` or range over the string.

</details>
