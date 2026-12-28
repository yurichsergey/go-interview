# 21 — A generic stack that does not leak

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/21-generic-stack) · [slices.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/21-generic-stack/slices.go) · [slices_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/21-generic-stack/slices_test.go)

## Task

In `slices.go`, implement a generic stack on top of a slice.

```go
type Stack[T any] struct {
	items []T // keep the elements in this field
}
```

- `Push(v T)` adds `v` to the top.
- `Pop() (T, bool)` removes and returns the top element. On an empty stack it returns the zero value and `false`.
- `Len() int` returns the number of elements.
- **`Pop` must reset the vacated slot to the zero value.** Otherwise the array still holds a reference to the popped value, and for pointer types that keeps the value from being garbage collected.

The zero value of `Stack[T]` must be usable without a constructor.

## Run the tests

```bash
go test ./topics/slices/21-generic-stack
```

## Hints

- The top of the stack is the last element of `items`.
- Read the top value into a local variable, set the slot to `zero`, then shrink with `s.items[:last]`.
- The test looks at `s.items[:2][1]` after a `Pop`. Think about why that slot is still reachable even though `len` is now 1.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Push` is a plain `append`. The zero value works because `append` on a nil slice is valid.
- `Pop` takes the value at `last`, clears that slot with `zero`, then shortens the slice. Shortening alone does not clear the array. The old value stays in memory, reachable through the spare capacity.
- Clearing the slot first is what makes a popped pointer collectible. This is the same reason exercise 14 mentions stale values after `RemoveAt`.
- Returning `zero, false` for an empty stack avoids a panic and lets the caller write `if v, ok := s.Pop(); ok { ... }`.

```go
func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	s.items[last] = zero
	s.items = s.items[:last]
	return v, true
}

func (s *Stack[T]) Len() int {
	return len(s.items)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/21-generic-stack`.

</details>
