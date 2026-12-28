package exercise

import "testing"

func TestMaxPathSum(t *testing.T) {
	tests := []struct {
		name string
		root *TreeNode
		want int
	}{
		{
			"three nodes",
			&TreeNode{Val: 1, Left: &TreeNode{Val: 2}, Right: &TreeNode{Val: 3}},
			6,
		},
		{
			"path through the root goes negative below",
			&TreeNode{
				Val:   -10,
				Left:  &TreeNode{Val: 9},
				Right: &TreeNode{Val: 20, Left: &TreeNode{Val: 15}, Right: &TreeNode{Val: 7}},
			},
			42,
		},
		{
			"single negative node",
			&TreeNode{Val: -3},
			-3,
		},
		{
			"path inside one subtree",
			&TreeNode{Val: 1, Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 3}}},
			6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaxPathSum(tt.root); got != tt.want {
				t.Errorf("MaxPathSum() = %d, want %d", got, tt.want)
			}
		})
	}
}
