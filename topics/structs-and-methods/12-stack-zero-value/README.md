# 12 — A stack that is ready to use

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/12-stack-zero-value) · [structs.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/12-stack-zero-value/structs.go) · [structs_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/12-stack-zero-value/structs_test.go)

## Task

In `structs.go`, implement a last-in, first-out stack of ints. `var s Stack` must be a working empty stack.

- `(s *Stack) Push(v int)` — add `v` to the top.
- `(s *Stack) Pop() (int, bool)` — remove and return the top value. When the stack is empty, return `0, false`.
- `(s Stack) Len() int` — return the number of values.

Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/structs-and-methods/12-stack-zero-value
```

The tests fail until you implement the methods.

## Hints

- Keep the values in the `items` slice. The top of the stack is the last element.
- `append` adds to the end. To remove the last element, reslice to `items[:n-1]`.
- Check for an empty stack before you read the top, so `Pop` never indexes an empty slice.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A stack of slices works well because `append` adds to the end, and the end is the top.
- `Pop` returns the last element and reslices to drop it. A reslice is cheap, because it does not copy the values.
- `Push` and `Pop` change the stack, so they use pointer receivers. `Len` only reads, so it uses a value receiver. Mixing receiver kinds on one type is allowed, but it can confuse readers, so keep an eye on it.

```go
func (s *Stack) Push(v int) {
	s.items = append(s.items, v)
}

func (s *Stack) Pop() (int, bool) {
	n := len(s.items)
	if n == 0 {
		return 0, false
	}
	v := s.items[n-1]
	s.items = s.items[:n-1]
	return v, true
}

func (s Stack) Len() int {
	return len(s.items)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/structs-and-methods/12-stack-zero-value`.

</details>
