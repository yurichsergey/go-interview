//go:build solution

package exercise

// TreeNode is a node of a binary tree.
type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

// MaxPathSum returns the largest sum of values along any path between two nodes in the
// tree. A path goes up and then down, and it may start and end at any node, and it may
// use only one node. The tree has at least one node.
func MaxPathSum(root *TreeNode) int {
	best := root.Val
	var gain func(n *TreeNode) int
	// gain returns the best sum of a path that starts at n and goes down into one
	// subtree, or nothing. It also records the best path that bends at n.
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
