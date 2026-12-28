package exercise

import (
	"slices"
	"testing"
)

// build makes a list from vals, in order.
func build(vals ...int) *ListNode {
	var head *ListNode
	for i := len(vals) - 1; i >= 0; i-- {
		head = &ListNode{Val: vals[i], Next: head}
	}
	return head
}

// values reads a list back into a slice.
func values(head *ListNode) []int {
	var out []int
	for n := head; n != nil; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

func TestReverseList(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"three", []int{1, 2, 3}, []int{3, 2, 1}},
		{"two", []int{1, 2}, []int{2, 1}},
		{"one", []int{9}, []int{9}},
		{"empty", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := values(ReverseList(build(tt.in...)))
			if !slices.Equal(got, tt.want) {
				t.Errorf("ReverseList(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
