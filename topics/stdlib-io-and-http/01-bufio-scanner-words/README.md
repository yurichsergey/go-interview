# 01 — Scan a reader word by word

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/01-bufio-scanner-words) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/01-bufio-scanner-words/main.go)

## Question

```go
func main() {
	s := bufio.NewScanner(strings.NewReader("one two\nthree"))
	s.Split(bufio.ScanWords)

	n := 0
	for s.Scan() {
		n++
		fmt.Print(s.Text(), ";")
	}
	fmt.Println(n)
}
```

Predict the output. `bufio.Scanner` reads a stream in tokens. `ScanWords` splits on any white space, including newlines. How many tokens are there, and what does `fmt.Print` print between two strings?

Run it: `go run ./topics/stdlib-io-and-http/01-bufio-scanner-words`

<details markdown="1">
<summary>Answer</summary>

```text
one;two;three;3
```

**Explanation**

- `bufio.NewScanner` wraps any `io.Reader`. Here the reader is a string, but files, network connections and `os.Stdin` work the same way.
- `ScanWords` is one of several split functions. The default is `ScanLines`, and `ScanWords` treats the newline between `two` and `three` as a separator.
- `fmt.Print` adds a space only between two operands when neither is a string. Both operands here are strings, so there is no space, and the output is `one;two;three;`.
- `Scan` returns `false` at the end of input or on an error. Check `s.Err()` after the loop to tell the two apart.

</details>
