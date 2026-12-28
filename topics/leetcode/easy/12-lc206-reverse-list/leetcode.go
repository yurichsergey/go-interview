//go:build !solution

package exercise

// ListNode is a node of a singly linked list.
type ListNode struct {
	Val  int
	Next *ListNode
}

// ReverseList reverses the list starting at head and returns the new head. It reuses
// the existing nodes. A nil list gives nil.
func ReverseList(head *ListNode) *ListNode {
	// TODO: implement
	return head
}
