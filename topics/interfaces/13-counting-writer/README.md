# 13 — A counting writer

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/13-counting-writer) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/13-counting-writer/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/13-counting-writer/interfaces_test.go)

## Task

`io.Writer` is an interface with one method, `Write(p []byte) (n int, err error)`. Wrapping a writer with another writer is a common pattern. In `interfaces.go`, implement:

- `(*CountingWriter).Write(p []byte) (int, error)` — write `p` to `W`, add the number of bytes written to `N`, and return exactly what `W.Write` returned.

Do not change the struct or the method signature.

## Run the tests

```bash
go test ./topics/interfaces/13-counting-writer
```

The tests fail until you implement the method.

## Hints

- Call `c.W.Write(p)`. Its results are the results you return.
- Add the returned `n` to `c.N`, not `len(p)`. A writer can accept fewer bytes than it was given, and then it also returns an error.
- The test checks the error with `errors.Is`, so pass it through unchanged.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `CountingWriter` is a decorator. It has the same method set as the writer it wraps, so anything that takes an `io.Writer` can use it. The standard library does this too, for example with `bufio` and `gzip`.
- The count uses the `n` from the wrapped writer, because a short write must not be counted in full.
- The method uses a pointer receiver because it changes `N`. Only `*CountingWriter` satisfies `io.Writer` (see exercise 11).

```go
func (c *CountingWriter) Write(p []byte) (int, error) {
	n, err := c.W.Write(p)
	c.N += n
	return n, err
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/13-counting-writer`.

</details>
