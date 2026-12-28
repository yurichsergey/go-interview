//go:build !solution

package exercise

// Node is one element of a singly linked list.
type Node struct {
	Val  int
	Next *Node
}

// Len returns the number of nodes from n to the end of the list. It works on a nil
// receiver: n.Len() on a nil *Node returns 0.
func (n *Node) Len() int {
	// TODO: implement
	return 0
}
