# 20 — Split a slice into chunks

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/20-chunk) · [slices.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/20-chunk/slices.go) · [slices_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/20-chunk/slices_test.go)

## Task

In `slices.go`, implement `Chunk(s []int, n int) [][]int`.

- Split `s` into consecutive chunks of at most `n` elements. `Chunk([1 2 3 4 5], 2)` returns `[[1 2] [3 4] [5]]`.
- `n` is greater than `0`. An empty input returns an empty result.
- Each chunk must have `cap == len`. This is the hard part: if a chunk had spare capacity, `append` on it would overwrite the first element of the next chunk.

## Run the tests

```bash
go test ./topics/slices/20-chunk
```

## Hints

- Loop with `for start := 0; start < len(s); start += n`.
- The end of a chunk is `min(start+n, len(s))`. `min` is a builtin since Go 1.21.
- A 3-index slice `s[start:end:end]` sets `cap` to `end - start`, which is the length.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The loop steps through the slice `n` elements at a time. The last step is clipped to `len(s)` with `min`.
- `s[start:end:end]` is a full slice expression (exercise 11). Its third index sets `cap = end - start`, so each chunk's capacity equals its length.
- Without it, `s[start:end]` would have capacity running to the end of `s`. Then `append(chunks[0], x)` would write into `chunks[1][0]`.
- The result is built with `append`, so an empty input leaves `chunks` as `nil`. `len` of `nil` is 0, so callers can range over it safely.

```go
func Chunk(s []int, n int) [][]int {
	var chunks [][]int
	for start := 0; start < len(s); start += n {
		end := min(start+n, len(s))
		chunks = append(chunks, s[start:end:end])
	}
	return chunks
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/20-chunk`.

</details>
