package exercise

import "testing"

func TestLenNilReceiver(t *testing.T) {
	var n *Node
	if got := n.Len(); got != 0 {
		t.Errorf("nil.Len() = %d, want 0", got)
	}
}

func TestLenCountsNodes(t *testing.T) {
	c := &Node{Val: 3}
	b := &Node{Val: 2, Next: c}
	a := &Node{Val: 1, Next: b}
	if got := a.Len(); got != 3 {
		t.Errorf("Len() of 3 nodes = %d, want 3", got)
	}
	if got := b.Len(); got != 2 {
		t.Errorf("Len() from the middle = %d, want 2", got)
	}
}

func TestLenSingle(t *testing.T) {
	if got := (&Node{Val: 9}).Len(); got != 1 {
		t.Errorf("Len() of one node = %d, want 1", got)
	}
}
