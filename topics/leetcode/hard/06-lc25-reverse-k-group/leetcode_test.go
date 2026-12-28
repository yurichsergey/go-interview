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

func TestReverseKGroup(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		k    int
		want []int
	}{
		{"k two", []int{1, 2, 3, 4, 5}, 2, []int{2, 1, 4, 3, 5}},
		{"k three", []int{1, 2, 3, 4, 5}, 3, []int{3, 2, 1, 4, 5}},
		{"k one", []int{1, 2, 3}, 1, []int{1, 2, 3}},
		{"k equals length", []int{1, 2}, 2, []int{2, 1}},
		{"k larger than length", []int{1, 2}, 5, []int{1, 2}},
		{"empty", nil, 2, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := values(ReverseKGroup(build(tt.in...), tt.k))
			if !slices.Equal(got, tt.want) {
				t.Errorf("ReverseKGroup(%v, %d) = %v, want %v", tt.in, tt.k, got, tt.want)
			}
		})
	}
}
