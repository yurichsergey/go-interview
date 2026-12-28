# 11 — Swap the values behind two pointers

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/11-swap-through-pointers) · [memory.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/11-swap-through-pointers/memory.go) · [memory_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/11-swap-through-pointers/memory_test.go)

## Task

In `memory.go`, implement `Swap(a, b *int)`. It exchanges the values that `a` and `b` point to, so the variables they point to swap their numbers. The pointers themselves do not change.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/pointers-and-memory/11-swap-through-pointers
```

The tests fail until you implement the function.

## Hints

- Use `*a` and `*b` to read and write the values.
- Go's tuple assignment swaps two values in one line, `*a, *b = *b, *a`.
- Swapping a pointer with itself leaves the value the same, and the code above handles that.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `*a` and `*b` refer to the variables, so writing to them changes the caller's numbers.
- The right side is evaluated first, so both values are read before either is written. That is why one line is enough for a swap.
- Passing pointers is how Go changes a caller's variable. Without a pointer, `Swap` would only swap its own copies.

```go
func Swap(a, b *int) {
	*a, *b = *b, *a
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/pointers-and-memory/11-swap-through-pointers`.

</details>
