//go:build !solution

package exercise

// Node is one element of a singly linked list.
type Node struct {
	Val  int
	Next *Node
}

// Reverse reverses the list that starts at head, by changing the Next pointers. It
// returns the new head. For a nil list it returns nil.
func Reverse(head *Node) *Node {
	// TODO: implement
	return head
}
