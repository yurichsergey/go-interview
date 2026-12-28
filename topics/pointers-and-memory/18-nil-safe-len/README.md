# 18 — A method that works on a nil pointer

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/18-nil-safe-len) · [memory.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/18-nil-safe-len/memory.go) · [memory_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/18-nil-safe-len/memory_test.go)

## Task

A method with a pointer receiver can be called on a `nil` pointer. The method then has to check for `nil` itself. In `memory.go`, implement `(n *Node) Len() int`. It counts the nodes from `n` to the end of the list.

- `n` may be `nil`. Then the method returns `0`, and it must not panic.
- Otherwise `Len` counts `n` and every node after it.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/pointers-and-memory/18-nil-safe-len
```

The tests fail until you implement the method.

## Hints

- Calling a method on a nil pointer is allowed. The receiver is `nil` inside the method.
- Do not read `n.Val` or `n.Next` before you check `n != nil`.
- A `for` loop that starts at `cur := n` and stops at `nil` handles both cases, including `nil` itself.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A method call on a nil pointer does not panic by itself. The panic happens only when the method reads through the pointer.
- The loop condition `cur != nil` is the check. For a `nil` receiver, the loop body never runs, so the count is `0`.
- This is the idea behind the standard library's nil-safe methods, which keep callers from writing `if x != nil` everywhere.

```go
func (n *Node) Len() int {
	count := 0
	for cur := n; cur != nil; cur = cur.Next {
		count++
	}
	return count
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/pointers-and-memory/18-nil-safe-len`.

</details>
