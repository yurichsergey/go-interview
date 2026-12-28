# 08 — Invalid UTF-8 becomes U+FFFD

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/08-invalid-utf8-range) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/08-invalid-utf8-range/main.go)

## Question

```go
func main() {
	bad := "a\xffb"
	for i, r := range bad {
		fmt.Printf("%d %U\n", i, r)
	}
	fmt.Println(len(bad), utf8.ValidString(bad))
}
```

Predict the four lines. The byte `\xff` is not valid UTF-8. What does `range` give for it, and how far does it move?

Run it: `go run ./topics/strings-runes-bytes/08-invalid-utf8-range`

<details markdown="1">
<summary>Answer</summary>

```text
0 U+0061
1 U+FFFD
2 U+0062
3 false
```

**Explanation**

- `range` decodes the bytes as UTF-8. The byte `0xff` cannot start any character, so `range` gives the replacement character `U+FFFD` for it.
- The bad byte counts as one step, so the `b` is at index `2`.
- The string is 3 bytes long, and `utf8.ValidString` reports that it is not valid UTF-8.
- Data from outside (files, network) may not be valid UTF-8. Check it with `utf8.ValidString` when correctness matters.

</details>
