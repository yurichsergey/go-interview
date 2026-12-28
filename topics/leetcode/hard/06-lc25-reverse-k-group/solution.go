//go:build solution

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
	// Check that a full group of k nodes exists before reversing it.
	end := head
	for i := 0; i < k; i++ {
		if end == nil {
			return head
		}
		end = end.Next
	}

	// Reverse the first k nodes. prev ends at the new head of the group, and head
	// becomes the tail, which must point to the reversed rest of the list.
	var prev *ListNode
	cur := head
	for i := 0; i < k; i++ {
		next := cur.Next
		cur.Next = prev
		prev = cur
		cur = next
	}
	head.Next = ReverseKGroup(cur, k)
	return prev
}
