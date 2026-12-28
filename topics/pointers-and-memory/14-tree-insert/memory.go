//go:build !solution

package exercise

// Tree is a binary search tree of ints. Values smaller than Val go left, and values
// larger go right. Equal values are not inserted again.
type Tree struct {
	Val         int
	Left, Right *Tree
}

// Insert adds v to the tree rooted at root and returns the root. If root is nil, it
// returns a new tree with v as its only node. If v is already in the tree, the tree
// is unchanged.
func Insert(root *Tree, v int) *Tree {
	// TODO: implement
	return root
}

// InOrder returns the values of the tree in ascending order. A nil tree gives an
// empty slice.
func InOrder(root *Tree) []int {
	// TODO: implement
	return nil
}
