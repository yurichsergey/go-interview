# 04 — Converting to []byte copies the string

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/04-string-immutable-copy) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/04-string-immutable-copy/main.go)

## Question

```go
func main() {
	s := "hello"
	b := []byte(s)
	b[0] = 'J'
	fmt.Println(s, string(b))

	r := []rune("héllo")
	r[1] = 'e'
	fmt.Println(string(r), len(string(r)))
}
```

Predict the two lines. Does changing `b` change `s`? After `r[1] = 'e'`, how many bytes does the new string take?

Run it: `go run ./topics/strings-runes-bytes/04-string-immutable-copy`

<details markdown="1">
<summary>Answer</summary>

```text
hello Jello
hello 5
```

**Explanation**

- A string cannot be changed in place. `[]byte(s)` makes a new, mutable copy, so changing `b` leaves `s` as it was.
- `string(b)` makes another copy from the bytes, so the output shows `Jello`.
- `[]rune("héllo")` decodes the string into characters. Replacing `é` with the ASCII `e` gives a string of 5 bytes, which is shorter than the original 6.
- Each conversion copies the data, so converting in a loop can be expensive. Build the result once.

</details>
