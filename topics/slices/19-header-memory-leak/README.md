# 19 — The sub-slice that keeps a huge array alive

**Difficulty:** Hard · **Type:** Predict the problem, then implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/19-header-memory-leak) · [slices.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/19-header-memory-leak/slices.go) · [slices_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/19-header-memory-leak/slices_test.go)

## Scenario

A parser reads a 100 MB file into `data []byte`. It needs only the first 4 bytes (a file header) and keeps them in a long-lived struct:

```go
type Meta struct {
	Magic []byte
}

m := Meta{Magic: data[:4]}
```

Once `data` goes out of scope, the 100 MB array should be freed. Is it?

**Answer:** No. `data[:4]` is a slice header that points into the **same** 100 MB array. The garbage collector keeps an array alive while any slice points into it, so the whole buffer stays in memory as long as `m` lives.

## Task

In `slices.go`, implement `Header(data []byte, n int) []byte`. It returns the first `n` bytes as a **new** slice that:

- has the same contents as `data[:n]`,
- does not share memory with `data`, so changing one does not change the other,
- has `cap == len`, so it does not hold on to any spare capacity.

Assume `0 <= n <= len(data)`.

## Run the tests

```bash
go test ./topics/slices/19-header-memory-leak
```

## Hints

- `make([]byte, n)` followed by `copy` gives you a fresh array of exactly `n` bytes.
- `slices.Clone` and `append` can round capacity up to a size class (see exercise 05). Check `cap` in the test before you rely on them.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Sub-slicing never copies. `data[:n]` keeps the original array alive, which is the memory leak in the scenario.
- The fix is to copy the bytes you need into a new array. `make` + `copy` allocates exactly `n` bytes, so the big buffer can be collected once nothing else refers to it.
- `slices.Clone(data[:n])` also copies, but it is built on `append`, which may round `cap` up. `TestHeaderExactCapacity` catches that.
- The same issue appears anywhere you keep a small piece of a large buffer: log lines, network packets, substrings of big strings (`strings.Clone` exists for the same reason).

```go
func Header(data []byte, n int) []byte {
	out := make([]byte, n)
	copy(out, data[:n])
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/19-header-memory-leak`.

</details>
