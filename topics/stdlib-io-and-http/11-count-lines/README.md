# 11 — Count lines with bufio.Scanner

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/11-count-lines) · [stdlib.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/11-count-lines/stdlib.go) · [stdlib_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/11-count-lines/stdlib_test.go)

## Task

In `stdlib.go`, implement `CountLines(r io.Reader) (int, error)`. It counts the lines the reader gives.

- A last line without a newline still counts, so `"a\nb"` has 2 lines.
- An empty reader has 0 lines.
- If reading fails, return the count so far and the error. The test gives a reader that always fails.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/stdlib-io-and-http/11-count-lines
```

The tests fail until you implement the function.

## Hints

- `bufio.NewScanner(r)` splits the input into lines by default.
- Call `Scan` in a loop, counting each `true`.
- `Scan` returns `false` at the end and on an error, so check `s.Err()` after the loop.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `bufio.Scanner` does the splitting. By default it gives one token per line, without the newline, and it counts a final line that has no newline.
- `Scan` returns `false` for both the end of input and an error. `s.Err()` tells them apart: it is `nil` at the normal end.
- The reader is read in chunks, so the function uses little memory, even for a large file.

```go
func CountLines(r io.Reader) (int, error) {
	s := bufio.NewScanner(r)
	n := 0
	for s.Scan() {
		n++
	}
	return n, s.Err()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/stdlib-io-and-http/11-count-lines`.

</details>
