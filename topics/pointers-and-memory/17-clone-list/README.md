# 17 — Deep-copy a linked list

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/17-clone-list) · [memory.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/17-clone-list/memory.go) · [memory_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/17-clone-list/memory_test.go)

## Task

Copying the `head` pointer of a list copies only the first node's address, so both lists share every node. In `memory.go`, implement `CloneList(head *Node) *Node`. It returns a list with new nodes that hold the same values in the same order.

- Changing a node of the copy must not change the original, and the other way round.
- A nil list gives `nil`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/pointers-and-memory/17-clone-list
```

The tests fail until you implement the function.

## Hints

- Walk the original list with a loop. For each node, make a new node with the same `Val`.
- Keep two pointers while you build the copy: the first new node, to return, and the last one, to link the next node onto.
- The first new node needs special handling, because there is no last node yet.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Every node in the copy is new. Nothing from the original is reused, so the two lists are independent.
- `last` is the tail of the copy so far. Linking each new node onto `last` builds the list in order, and `first` is returned at the end.
- The `if last == nil` branch handles the first node, which becomes the head.

```go
func CloneList(head *Node) *Node {
	var first, last *Node
	for n := head; n != nil; n = n.Next {
		c := &Node{Val: n.Val}
		if last == nil {
			first = c
		} else {
			last.Next = c
		}
		last = c
	}
	return first
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/pointers-and-memory/17-clone-list`.

</details>
