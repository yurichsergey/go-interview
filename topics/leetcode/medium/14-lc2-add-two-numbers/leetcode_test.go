package exercise

import (
	"slices"
	"testing"
)

// build makes a list from digits, in order.
func build(digits ...int) *ListNode {
	var head *ListNode
	for i := len(digits) - 1; i >= 0; i-- {
		head = &ListNode{Val: digits[i], Next: head}
	}
	return head
}

// digits reads a list back into a slice.
func digits(head *ListNode) []int {
	var out []int
	for n := head; n != nil; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

func TestAddTwoNumbers(t *testing.T) {
	tests := []struct {
		name string
		a, b []int
		want []int
	}{
		{"342 + 465", []int{2, 4, 3}, []int{5, 6, 4}, []int{7, 0, 8}},
		{"zero", []int{0}, []int{0}, []int{0}},
		{"carry grows the list", []int{9, 9, 9, 9, 9, 9, 9}, []int{9, 9, 9, 9}, []int{8, 9, 9, 9, 0, 0, 0, 1}},
		{"different lengths", []int{1}, []int{9, 9}, []int{0, 0, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := digits(AddTwoNumbers(build(tt.a...), build(tt.b...)))
			if !slices.Equal(got, tt.want) {
				t.Errorf("AddTwoNumbers(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
