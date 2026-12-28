//go:build !solution

package exercise

// Node is a tree node with a value and any number of children.
type Node struct {
	Value    int
	Children []*Node
}

// SumTree returns the sum of the values of every node in the tree rooted at
// root. A nil root has sum 0. The sums of the child subtrees are computed in
// parallel, one goroutine per child, and each goroutine waits for the
// subtrees below it before it returns.
func SumTree(root *Node) int {
	// TODO: implement
	return 0
}
