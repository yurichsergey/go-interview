# 23 — An io.Reader wrapper

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/23-upper-reader) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/23-upper-reader/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/23-upper-reader/interfaces_test.go)

## Task

`io.Reader` is an interface with one method, `Read(p []byte) (n int, err error)`. Many programs read through wrappers like this one, such as `bufio`, `gzip` and `io.LimitReader`. In `interfaces.go`, implement:

- `(UpperReader).Read(p []byte) (int, error)` — read from `R` into `p`, convert the ASCII lower-case letters among the first `n` bytes to upper case, and return the same `n` and `err` that `R` returned.

Only the first `n` bytes are valid after a read. Bytes past `n` may still hold old data, so do not change them. Do not change the signature.

## Run the tests

```bash
go test ./topics/interfaces/23-upper-reader
```

The tests fail until you implement the method.

## Hints

- Call `u.R.Read(p)` first, then change only `p[:n]`.
- Return `err` even when `n > 0`. An `io.Reader` can return data and `io.EOF` in the same call.
- `'a' - 'A'` is the difference between lower and upper case, so subtracting it from a lower-case byte gives the upper-case byte.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `UpperReader` is a decorator. It satisfies `io.Reader`, so anything that reads from an `io.Reader` can use it without changes.
- A reader may return fewer bytes than `len(p)`, and the test uses `iotest.OneByteReader` to check that. Changing bytes past `n` would corrupt data from an earlier read.
- Returning `err` together with `n` follows the `io.Reader` contract. `io.ReadAll` handles this correctly.

```go
func (u UpperReader) Read(p []byte) (int, error) {
	n, err := u.R.Read(p)
	for i := 0; i < n; i++ {
		if 'a' <= p[i] && p[i] <= 'z' {
			p[i] -= 'a' - 'A'
		}
	}
	return n, err
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/23-upper-reader`.

</details>
