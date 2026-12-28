//go:build solution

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
	var first, last *Node
	for n := head; n != nil; n = n.Next {
		c := &Node{Val: n.Val}
		if last == nil {
			first = c
		} else {
			last.Next = c
		}
		last = c
	}
	return first
}
