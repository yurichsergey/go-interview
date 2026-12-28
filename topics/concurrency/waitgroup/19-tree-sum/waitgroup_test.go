package exercise

import "testing"

func TestSumTree(t *testing.T) {
	leaf := func(v int) *Node { return &Node{Value: v} }

	// A chain of 50 nodes, each the child of the previous one: 1 + 2 + ... + 50.
	chain := leaf(1)
	cur := chain
	for v := 2; v <= 50; v++ {
		next := leaf(v)
		cur.Children = []*Node{next}
		cur = next
	}

	tests := []struct {
		name string
		root *Node
		want int
	}{
		{"nil", nil, 0},
		{"single node", leaf(5), 5},
		{
			"two levels",
			&Node{Value: 1, Children: []*Node{leaf(2), leaf(5)}},
			8,
		},
		{
			"uneven tree",
			&Node{Value: 1, Children: []*Node{
				{Value: 2, Children: []*Node{leaf(3), leaf(4)}},
				leaf(5),
			}},
			15,
		},
		{"deep chain", chain, 1275},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SumTree(tt.root); got != tt.want {
				t.Errorf("SumTree() = %d, want %d", got, tt.want)
			}
		})
	}
}
