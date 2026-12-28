//go:build solution

package exercise

import "container/heap"

// minHeap is a min-heap of ints, used through container/heap.
type minHeap []int

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(x any) { *h = append(*h, x.(int)) }

func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// FindKthLargest returns the k-th largest value in nums, counting duplicates. For
// example, in [3 2 3 1 2 4 5 5 6] the 4th largest is 4. k is between 1 and len(nums).
// Use a heap (container/heap) of at most k values, so the run time is O(n log k).
func FindKthLargest(nums []int, k int) int {
	h := &minHeap{}
	for _, n := range nums {
		heap.Push(h, n)
		if h.Len() > k {
			heap.Pop(h)
		}
	}
	return (*h)[0]
}
