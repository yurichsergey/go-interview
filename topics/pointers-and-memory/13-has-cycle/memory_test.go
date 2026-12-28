package exercise

import "testing"

func TestHasCycleNilAndSingle(t *testing.T) {
	if HasCycle(nil) {
		t.Error("HasCycle(nil) = true, want false")
	}
	if HasCycle(&Node{Val: 1}) {
		t.Error("HasCycle(single node) = true, want false")
	}
}

func TestHasCycleStraightList(t *testing.T) {
	c := &Node{Val: 3}
	b := &Node{Val: 2, Next: c}
	a := &Node{Val: 1, Next: b}
	if HasCycle(a) {
		t.Error("HasCycle(1 -> 2 -> 3) = true, want false")
	}
}

func TestHasCycleLoopBack(t *testing.T) {
	c := &Node{Val: 3}
	b := &Node{Val: 2, Next: c}
	a := &Node{Val: 1, Next: b}
	c.Next = b // the last node points back into the list
	if !HasCycle(a) {
		t.Error("HasCycle(list with a loop) = false, want true")
	}
}

func TestHasCycleSelfLoop(t *testing.T) {
	a := &Node{Val: 1}
	a.Next = a
	if !HasCycle(a) {
		t.Error("HasCycle(node pointing to itself) = false, want true")
	}
}
