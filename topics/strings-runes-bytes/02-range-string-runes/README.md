# 02 — range over a string gives byte indexes

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/02-range-string-runes) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/02-range-string-runes/main.go)

## Question

```go
func main() {
	for i, r := range "aé日" {
		fmt.Printf("%d %c %d\n", i, r, r)
	}
}
```

Predict the three lines. What are the values of `i`? Do they go up by one each time?

Run it: `go run ./topics/strings-runes-bytes/02-range-string-runes`

<details markdown="1">
<summary>Answer</summary>

```text
0 a 97
1 é 233
3 日 26085
```

**Explanation**

- `range` over a string decodes UTF-8 one rune at a time. `i` is the byte offset where each rune starts, not the rune count.
- `a` takes one byte, so the next rune starts at `1`. `é` takes two bytes, so the next rune starts at `3`, which is why `i` skips from `1` to `3`.
- `%d` on the rune prints its code point. `%c` prints it as a character.
- Use the index from `range` only with the string's own byte offsets, for example `s[i:]`.

</details>
