# 12 — Reverse a linked list in place

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/12-reverse-list) · [memory.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/12-reverse-list/memory.go) · [memory_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/12-reverse-list/memory_test.go)

## Task

In `memory.go`, the stub defines `Node`, a list element with a `Val` and a `Next` pointer. Implement `Reverse(head *Node) *Node`. It reverses the list by changing the `Next` pointers, so no new nodes are created. It returns the new head.

- `1 → 2 → 3` becomes `3 → 2 → 1`, and the function returns the node with value `3`.
- For a nil list, return `nil`.

Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/pointers-and-memory/12-reverse-list
```

The tests fail until you implement the function.

## Hints

- Keep three pointers while you walk the list: the current node, the one before it, and the next one. Save `cur.Next` before you change it, because changing it loses the rest of the list.
- Each node should point back at the node before it. The first node points to `nil`.
- When the walk ends, the last node you visited is the new head.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each step does three things. It saves the rest of the list in `next`, points the current node back at `prev`, and moves `prev` and `cur` forward.
- The first node ends up pointing to `nil`, which makes it the tail. The last node visited becomes the head, so `prev` is returned.
- Saving `next` before changing `cur.Next` is the key step. Without it, the rest of the list would be unreachable.

```go
func Reverse(head *Node) *Node {
	var prev *Node
	for cur := head; cur != nil; {
		next := cur.Next
		cur.Next = prev
		prev = cur
		cur = next
	}
	return prev
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/pointers-and-memory/12-reverse-list`.

</details>
