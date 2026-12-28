package exercise

import "testing"

// build makes a list from the values in order.
func build(vals ...int) *Node {
	var head *Node
	for i := len(vals) - 1; i >= 0; i-- {
		head = &Node{Val: vals[i], Next: head}
	}
	return head
}

// values reads a list back into a slice.
func values(head *Node) []int {
	var out []int
	for n := head; n != nil; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

func TestReverse(t *testing.T) {
	got := values(Reverse(build(1, 2, 3)))
	want := []int{3, 2, 1}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("Reverse(1 2 3) = %v, want %v", got, want)
	}
}

func TestReverseSingleAndNil(t *testing.T) {
	if got := values(Reverse(build(5))); len(got) != 1 || got[0] != 5 {
		t.Errorf("Reverse(5) = %v, want [5]", got)
	}
	if got := Reverse(nil); got != nil {
		t.Errorf("Reverse(nil) = %v, want nil", got)
	}
}
