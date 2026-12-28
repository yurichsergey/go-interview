//go:build solution

package exercise

import "sync"

// Node is a tree node with a value and any number of children.
type Node struct {
	Value    int
	Children []*Node
}

// SumTree returns the sum of the values of every node in the tree rooted at
// root. A nil root has sum 0. The sums of the child subtrees are computed in
// parallel, one goroutine per child, and each goroutine waits for the
// subtrees below it before it returns.
func SumTree(root *Node) int {
	if root == nil {
		return 0
	}

	sums := make([]int, len(root.Children)) // each goroutine writes only its own element
	var wg sync.WaitGroup
	for i, child := range root.Children {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sums[i] = SumTree(child)
		}()
	}
	wg.Wait()

	total := root.Value
	for _, s := range sums {
		total += s
	}
	return total
}
