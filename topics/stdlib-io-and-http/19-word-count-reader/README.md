# 19 — Count words with a scanner split function

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/19-word-count-reader) · [stdlib.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/19-word-count-reader/stdlib.go) · [stdlib_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/19-word-count-reader/stdlib_test.go)

## Task

In `stdlib.go`, implement `WordCount(r io.Reader) (int, error)`. It counts the words in the reader. Words are separated by any white space, including newlines, and runs of white space count as one separator.

- `"one two\n three\n"` has 3 words.
- An empty reader, or one with only white space, has 0 words.
- If reading fails, return the error.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/stdlib-io-and-http/19-word-count-reader
```

The tests fail until you implement the function.

## Hints

- Exercise 01 of this topic used `s.Split(bufio.ScanWords)`. The same call works here.
- Then the loop is the same as the line count in exercise 11, with `Scan` in a `for`.
- `Scan` returns `false` on an error too, so check `s.Err()` at the end.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `bufio.ScanWords` is a split function, so each `Scan` returns one word. White space of any length between words is skipped.
- The count is the number of successful `Scan` calls, and `s.Err()` reports a read failure.
- Choosing a different split function changes what counts as one item. The same loop counts lines, words or runes, depending on the function you pass to `Split`.

```go
func WordCount(r io.Reader) (int, error) {
	s := bufio.NewScanner(r)
	s.Split(bufio.ScanWords)
	n := 0
	for s.Scan() {
		n++
	}
	return n, s.Err()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/stdlib-io-and-http/19-word-count-reader`.

</details>
