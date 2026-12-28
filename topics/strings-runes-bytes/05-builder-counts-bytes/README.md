# 05 — strings.Builder and byte counts

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/05-builder-counts-bytes) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/05-builder-counts-bytes/main.go)

## Question

```go
func main() {
	var sb strings.Builder
	sb.WriteString("ab")
	sb.WriteByte('c')
	sb.WriteRune('é')
	fmt.Println(sb.String(), sb.Len())
}
```

Predict the output. How many bytes does the builder hold after each write? Which methods write bytes, and which write a character?

Run it: `go run ./topics/strings-runes-bytes/05-builder-counts-bytes`

<details markdown="1">
<summary>Answer</summary>

```text
abcé 5
```

**Explanation**

- `strings.Builder` collects bytes. `WriteString` and `WriteByte` add bytes, and `WriteRune` encodes a character as UTF-8 first.
- `ab` and `c` take 3 bytes. `é` takes 2 more, so `Len` is `5`.
- `Len` returns bytes, not characters. Use `utf8.RuneCountInString` on `sb.String()` to count characters.
- A builder is much faster than `s += ...` in a loop, because `+=` copies the whole string on each step. A builder must not be copied after it is used.

</details>
