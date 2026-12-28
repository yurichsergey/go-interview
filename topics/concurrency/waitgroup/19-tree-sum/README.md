# 19 — Sum a tree in parallel

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/19-tree-sum) · [waitgroup.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/19-tree-sum/waitgroup.go) · [waitgroup_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/19-tree-sum/waitgroup_test.go)

## Task

In `waitgroup.go`, the `Node` type is a tree: each node has a value and a list of children. Implement:

- `SumTree(root *Node) int` — return the sum of the values of all the nodes. A `nil` root gives `0`. For each node, compute the sums of its child subtrees in parallel, one goroutine per child. Wait for them, then add them up with the node's own value.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/waitgroup/19-tree-sum
```

The tests fail until you implement the function.

## Hints

- Start from the recursive version: `SumTree` of the root is the root's value plus `SumTree` of each child.
- Put each child's result in its own slot of a slice, as in exercise 06.
- Every call to `SumTree` makes its own WaitGroup, so the waits at different levels do not interfere.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each call handles one node. It starts one goroutine per child, and each goroutine runs `SumTree` on its child, which may start more goroutines. Parallelism comes from the tree's shape.
- Each level has its own WaitGroup, created inside the call. A parent cannot finish before its children, and siblings cannot wait on each other.
- The results go into `sums[i]`, so no lock is needed. The parent reads them only after `Wait`.
- For a very deep or very wide tree, one goroutine per node can be more than you need. This is fine for an exercise, and the chapter on patterns covers how to limit it.

```go
func SumTree(root *Node) int {
	if root == nil {
		return 0
	}

	sums := make([]int, len(root.Children))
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
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/waitgroup/19-tree-sum`.

</details>
