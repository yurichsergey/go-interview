package exercise

import (
	"slices"
	"testing"
)

func TestInsertAndInOrder(t *testing.T) {
	var root *Tree
	for _, v := range []int{5, 3, 8, 1, 4} {
		root = Insert(root, v)
	}
	if got := InOrder(root); !slices.Equal(got, []int{1, 3, 4, 5, 8}) {
		t.Errorf("InOrder() = %v, want [1 3 4 5 8]", got)
	}
}

func TestInsertDuplicateIsIgnored(t *testing.T) {
	var root *Tree
	root = Insert(root, 2)
	root = Insert(root, 2)
	root = Insert(root, 1)
	if got := InOrder(root); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("InOrder() after duplicate insert = %v, want [1 2]", got)
	}
}

func TestInOrderNil(t *testing.T) {
	if got := InOrder(nil); len(got) != 0 {
		t.Errorf("InOrder(nil) = %v, want empty", got)
	}
}

func TestInsertKeepsRoot(t *testing.T) {
	root := Insert(nil, 10)
	if got := Insert(root, 5); got != root {
		t.Error("Insert into an existing tree returned a different root")
	}
}
