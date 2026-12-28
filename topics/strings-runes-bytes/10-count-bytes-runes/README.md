# 10 — Byte offsets and rune counts

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/10-count-bytes-runes) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/10-count-bytes-runes/main.go)

## Question

```go
func main() {
	s := "日本語"
	fmt.Println(len(s), utf8.RuneCountInString(s), len([]rune(s)))
	fmt.Println(strings.Count(s, ""), strings.Index(s, "語"))
}
```

Predict the two lines. Each of these characters takes 3 bytes in UTF-8. What does `strings.Count` return for an empty separator? What is the byte offset of `語`?

Run it: `go run ./topics/strings-runes-bytes/10-count-bytes-runes`

<details markdown="1">
<summary>Answer</summary>

```text
9 3 3
4 6
```

**Explanation**

- `len` gives 9 bytes, `utf8.RuneCountInString` gives 3 characters, and converting to `[]rune` gives 3 runes. Only the byte count differs.
- `strings.Count(s, "")` is the number of characters plus one, because an empty string matches between every pair of characters and at both ends. Here that is `4`.
- `strings.Index` returns a byte offset. `語` starts after the first 6 bytes, so the answer is `6`, not `2`.
- Mixing byte offsets and character counts is a common source of bugs. Slice with byte offsets from `Index`, and count characters with `RuneCountInString`.

</details>
