//go:build solution

package exercise

// TreeNode is a node of a binary tree.
type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

// MaxDepth returns the number of nodes on the longest path from the root down to a
// leaf. An empty tree has depth 0.
func MaxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	return 1 + max(MaxDepth(root.Left), MaxDepth(root.Right))
}
