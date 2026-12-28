//go:build !solution

package exercise

// Node is one element of a singly linked list.
type Node struct {
	Val  int
	Next *Node
}

// CloneList returns a copy of the list that starts at head. The copy has new nodes
// with the same values in the same order, so changing the copy does not change the
// original. For a nil list it returns nil.
func CloneList(head *Node) *Node {
	// TODO: implement
	return nil
}
