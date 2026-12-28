# 03 — byte and rune are different types

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/03-byte-and-rune-types) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/03-byte-and-rune-types/main.go)

## Question

```go
func main() {
	s := "go"
	b := s[0]
	fmt.Printf("%T %v %c\n", b, b, b)

	r := []rune(s)[1]
	fmt.Printf("%T %v %c\n", r, r, r)
}
```

Predict the two lines. What types do `byte` and `rune` print as with `%T`? What are the values of `'g'` and `'o'`?

Run it: `go run ./topics/strings-runes-bytes/03-byte-and-rune-types`

<details markdown="1">
<summary>Answer</summary>

```text
uint8 103 g
int32 111 o
```

**Explanation**

- `byte` is an alias for `uint8`, and `rune` is an alias for `int32`. The alias names are for readability, so `%T` shows the underlying type.
- `s[0]` is a `byte` holding `103`, the code of `g`. `%c` prints it as the character `g`.
- `[]rune(s)[1]` is a `rune` holding `111`, the code of `o`.
- Use `byte` for raw data and `rune` for characters. A character is `rune` even when it fits in one byte.

</details>
