# 11 — Maximum depth of a binary tree

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/11-lc104-max-depth-tree) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/11-lc104-max-depth-tree/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/11-lc104-max-depth-tree/leetcode_test.go)

## Task

In `leetcode.go`, the stub defines `TreeNode` with a value and `Left` and `Right` children. Implement `MaxDepth(root *TreeNode) int`. It returns the number of nodes on the longest path from the root down to a leaf. An empty tree has depth `0`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/easy/11-lc104-max-depth-tree
```

The tests fail until you implement the function.

## Hints

- The depth of a tree is `1` plus the larger depth of its two subtrees.
- The empty tree is the base case, and its depth is `0`.
- A recursive function that calls itself on `Left` and `Right` is the natural shape.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The recursion follows the definition: a node adds one level to the deeper of its two subtrees.
- The `nil` check is the base case, so the recursion stops at the leaves.
- Every node is visited once, so the time is O(n). The recursion depth equals the tree height.

```go
func MaxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	return 1 + max(MaxDepth(root.Left), MaxDepth(root.Right))
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/11-lc104-max-depth-tree`.

</details>
