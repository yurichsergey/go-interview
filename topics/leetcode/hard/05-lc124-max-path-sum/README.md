# 05 — Binary tree maximum path sum

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/hard/05-lc124-max-path-sum) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/05-lc124-max-path-sum/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/05-lc124-max-path-sum/leetcode_test.go)

## Task

In `leetcode.go`, the stub defines `TreeNode`. Implement `MaxPathSum(root *TreeNode) int`. A path is any sequence of nodes where each step moves to a parent or a child. It may start and end anywhere, and a path of one node counts. Return the largest sum of values along any path.

- A tree with a single node `-3` gives `-3`.
- The tree `1` with children `2` and `3` gives `6`, the path `2 → 1 → 3`.

The tree has at least one node. Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/hard/05-lc124-max-path-sum
```

The tests fail until you implement the function.

## Hints

- For each node, compute the best sum of a path that goes down from it into one side. Only one side can continue upward.
- At each node, the best path that bends there uses both sides. Record it as a candidate answer.
- A side with a negative sum should count as `0`, because leaving it out is better.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The recursion returns the best one-sided path from a node, which is what the parent can extend. It also records the best two-sided path that turns at this node.
- Negative branches are dropped by taking `max(..., 0)`, so a bad subtree never lowers a path.
- Every node is visited once, so the time is O(n).

```go
func MaxPathSum(root *TreeNode) int {
	best := root.Val
	var gain func(n *TreeNode) int
	gain = func(n *TreeNode) int {
		if n == nil {
			return 0
		}
		left := max(gain(n.Left), 0)
		right := max(gain(n.Right), 0)
		best = max(best, n.Val+left+right)
		return n.Val + max(left, right)
	}
	gain(root)
	return best
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/hard/05-lc124-max-path-sum`.

</details>
