# 14 — A binary search tree with pointers

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/14-tree-insert) · [memory.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/14-tree-insert/memory.go) · [memory_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/14-tree-insert/memory_test.go)

## Task

The stub defines `Tree`, a node with a `Val` and pointers to a `Left` and a `Right` child. In `memory.go`, implement:

- `Insert(root *Tree, v int) *Tree` — add `v` in its place. A value smaller than a node's `Val` goes left, and a larger one goes right. If `root` is `nil`, return a new one-node tree. If `v` is already there, change nothing. Always return the root.
- `InOrder(root *Tree) []int` — return the values in ascending order. A nil tree gives an empty slice.

Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/pointers-and-memory/14-tree-insert
```

The tests fail until you implement the functions.

## Hints

- `Insert` is recursive. Go to the left or right child, insert there, and store the returned pointer back in the child.
- Returning the root from `Insert` is what makes an empty tree work. The caller writes `root = Insert(root, v)`.
- An in-order walk visits the left subtree, then the node, then the right subtree. For a binary search tree, that gives sorted output.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Insert` returns the subtree's root every time. Assigning the result back to `root.Left` or `root.Right` means a new node attaches to the right place, and the nil case creates the first node.
- The `switch` has no `default` branch, so an equal value falls through and returns the unchanged root.
- `InOrder` is recursive, and the `walk` closure appends into `out`. Visiting left, node, right, in that order, gives ascending values.

```go
func Insert(root *Tree, v int) *Tree {
	if root == nil {
		return &Tree{Val: v}
	}
	switch {
	case v < root.Val:
		root.Left = Insert(root.Left, v)
	case v > root.Val:
		root.Right = Insert(root.Right, v)
	}
	return root
}

func InOrder(root *Tree) []int {
	var out []int
	var walk func(*Tree)
	walk = func(t *Tree) {
		if t == nil {
			return
		}
		walk(t.Left)
		out = append(out, t.Val)
		walk(t.Right)
	}
	walk(root)
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/pointers-and-memory/14-tree-insert`.

</details>
