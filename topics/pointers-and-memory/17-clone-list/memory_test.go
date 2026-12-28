package exercise

import "testing"

func build(vals ...int) *Node {
	var head *Node
	for i := len(vals) - 1; i >= 0; i-- {
		head = &Node{Val: vals[i], Next: head}
	}
	return head
}

func values(head *Node) []int {
	var out []int
	for n := head; n != nil; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

func TestCloneListValues(t *testing.T) {
	orig := build(1, 2, 3)
	got := values(CloneList(orig))
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Errorf("CloneList(1 2 3) values = %v, want [1 2 3]", got)
	}
}

func TestCloneListNodesAreNew(t *testing.T) {
	orig := build(1, 2)
	c := CloneList(orig)
	if c == nil || c.Next == nil {
		t.Fatal("CloneList returned a list that is too short")
	}
	if c == orig || c.Next == orig.Next {
		t.Error("CloneList reused nodes of the original list")
	}
}

func TestCloneListChangesDoNotLeak(t *testing.T) {
	orig := build(1, 2)
	c := CloneList(orig)
	if c == nil || c.Next == nil {
		t.Fatal("CloneList returned a list that is too short")
	}
	c.Val = 100
	c.Next.Val = 200
	if orig.Val != 1 || orig.Next.Val != 2 {
		t.Errorf("changing the copy changed the original to %v", values(orig))
	}
}

func TestCloneListNil(t *testing.T) {
	if got := CloneList(nil); got != nil {
		t.Errorf("CloneList(nil) = %v, want nil", values(got))
	}
}
