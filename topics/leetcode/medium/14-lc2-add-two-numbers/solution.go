//go:build solution

package exercise

// ListNode is a node of a singly linked list.
type ListNode struct {
	Val  int
	Next *ListNode
}

// AddTwoNumbers adds two numbers, each stored as a list of digits in reverse order (the
// ones digit first), and returns their sum in the same form. For example, 342 + 465 is
// [2 4 3] + [5 6 4], which gives [7 0 8].
func AddTwoNumbers(l1, l2 *ListNode) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	carry := 0
	for l1 != nil || l2 != nil || carry != 0 {
		sum := carry
		if l1 != nil {
			sum += l1.Val
			l1 = l1.Next
		}
		if l2 != nil {
			sum += l2.Val
			l2 = l2.Next
		}
		carry = sum / 10
		tail.Next = &ListNode{Val: sum % 10}
		tail = tail.Next
	}
	return dummy.Next
}
