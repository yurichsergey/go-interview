# 16 — Kth largest element

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/16-lc215-kth-largest) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/16-lc215-kth-largest/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/16-lc215-kth-largest/leetcode_test.go)

## Task

In `leetcode.go`, implement `FindKthLargest(nums []int, k int) int`. Return the `k`-th largest value in `nums`, counting duplicates. In `[3 2 3 1 2 4 5 5 6]`, the 4th largest is `4`.

- `k` is between `1` and `len(nums)`.
- Use `container/heap`, keeping at most `k` values. The run time must be O(n log k).

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/16-lc215-kth-largest
```

The tests fail until you implement the function.

## Hints

- A min-heap of size `k` keeps the `k` largest values seen so far. Its smallest element is the `k`-th largest overall.
- For each value, push it. If the heap is now bigger than `k`, pop the smallest.
- `container/heap` needs a type with `Len`, `Less`, `Swap`, `Push` and `Pop`. The stub does not define one, so write it in your code.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Keeping only `k` values means the heap holds the largest `k` seen so far, and the smallest of those is the answer at the end.
- Each push or pop costs O(log k), so the total is O(n log k), which is better than sorting when `k` is small.
- The `minHeap` type implements the five methods that `container/heap` needs. `Push` and `Pop` take `any`, so they convert to and from `int`.

```go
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
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/16-lc215-kth-largest`.

</details>
