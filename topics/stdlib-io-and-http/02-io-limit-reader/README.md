# 02 — Limit how much a reader gives you

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/02-io-limit-reader) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/02-io-limit-reader/main.go)

## Question

```go
func main() {
	r := io.LimitReader(strings.NewReader("abcdef"), 3)
	b, err := io.ReadAll(r)
	fmt.Println(string(b), err)
}
```

Predict the output. `io.LimitReader` wraps a reader and stops it after a set number of bytes. What does `io.ReadAll` return, and what is the error?

Run it: `go run ./topics/stdlib-io-and-http/02-io-limit-reader`

<details markdown="1">
<summary>Answer</summary>

```text
abc <nil>
```

**Explanation**

- `io.LimitReader(r, 3)` returns a reader that gives at most 3 bytes, then reports end of input.
- `io.ReadAll` reads until the end of input, so it stops after `abc`.
- The end of input is not an error for `ReadAll`, so `err` is `nil`.
- Use a limit reader when the input comes from outside and could be huge, such as an upload. Reading without a limit can use all the memory.

</details>
