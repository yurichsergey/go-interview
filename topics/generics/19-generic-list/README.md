# 19 — A generic linked list

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/19-generic-list) · [generics.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/19-generic-list/generics.go) · [generics_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/19-generic-list/generics_test.go)

## Task

A linked list is a chain of nodes, each pointing to the next. The stub declares the generic `List[T]` and its `node[T]` type. In `generics.go`, implement:

- `(l *List[T]) PushFront(v T)` — put `v` at the front. Keep `size` up to date.
- `(l *List[T]) Len() int` — return the number of values.
- `(l *List[T]) ToSlice() []T` — return the values from front to back. An empty list gives an empty slice.

Do not change the names or signatures, and keep the existing struct fields.

## Run the tests

```bash
go test ./topics/generics/19-generic-list
```

The tests fail until you implement the methods.

## Hints

- A new node points at the old head: `&node[T]{val: v, next: l.head}`. Then make it the new head.
- Walk the list with `for n := l.head; n != nil; n = n.next`.
- `ToSlice` can use the stored `size` to allocate its result once.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `PushFront` is constant time. The new node links to the old head, and the list's head moves to the new node.
- `node[T]` is generic, so each node holds a value of the list's element type. Generic types can refer to each other with the same type parameter.
- `ToSlice` walks from the head to the end, so the values come out front to back, the opposite order from the pushes.
- The stored `size` avoids counting the nodes each time, so `Len` is constant time.

```go
func (l *List[T]) PushFront(v T) {
	l.head = &node[T]{val: v, next: l.head}
	l.size++
}

func (l *List[T]) Len() int {
	return l.size
}

func (l *List[T]) ToSlice() []T {
	out := make([]T, 0, l.size)
	for n := l.head; n != nil; n = n.next {
		out = append(out, n.val)
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/generics/19-generic-list`.

</details>
