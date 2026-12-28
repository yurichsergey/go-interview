//go:build !solution

package exercise

// Node is one element of a singly linked list.
type Node struct {
	Val  int
	Next *Node
}

// HasCycle reports whether following Next from head ever returns to a node that was
// already visited. A nil list has no cycle.
func HasCycle(head *Node) bool {
	// TODO: implement
	return false
}
