//go:build !solution

package exercise

// ListNode is a node of a singly linked list.
type ListNode struct {
	Val  int
	Next *ListNode
}

// ReverseKGroup reverses the nodes of the list k at a time, and returns the new head. If
// the number of nodes left at the end is less than k, those nodes stay as they are. k is
// at least 1. Reuse the existing nodes.
func ReverseKGroup(head *ListNode, k int) *ListNode {
	// TODO: implement
	return head
}
