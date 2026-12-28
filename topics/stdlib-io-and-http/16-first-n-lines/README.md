# 16 — Read only the first n lines

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/stdlib-io-and-http/16-first-n-lines) · [stdlib.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/16-first-n-lines/stdlib.go) · [stdlib_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/stdlib-io-and-http/16-first-n-lines/stdlib_test.go)

## Task

In `stdlib.go`, implement `FirstN(r io.Reader, n int) ([]string, error)`. It returns up to `n` lines from the reader, without their newlines.

- Stop reading once you have `n` lines. A large input should not be read to the end.
- If the reader has fewer than `n` lines, return all of them.
- For `n` of `0` or less, return an empty result.
- Return an error from the reader as it is.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/stdlib-io-and-http/16-first-n-lines
```

The tests fail until you implement the function.

## Hints

- `bufio.Scanner` gives one line per `Scan`, without the newline.
- Count the lines as you add them. When the count reaches `n`, stop the loop with `break`.
- Handle `n <= 0` first, so the loop never runs for it.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The loop stops after `n` lines, so the rest of the input is never read. This matters for a large file or a slow network connection.
- The `n <= 0` check comes first, so a zero or negative limit returns nothing without touching the reader.
- Returning `s.Err()` reports a read failure, while the lines read before it are still returned.

```go
func FirstN(r io.Reader, n int) ([]string, error) {
	var lines []string
	if n <= 0 {
		return lines, nil
	}
	s := bufio.NewScanner(r)
	for s.Scan() {
		lines = append(lines, s.Text())
		if len(lines) == n {
			break
		}
	}
	return lines, s.Err()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/stdlib-io-and-http/16-first-n-lines`.

</details>
