# 03 — Subsets (power set) by backtracking

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/03-lc78-subsets) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/03-lc78-subsets/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/03-lc78-subsets/leetcode_test.go)

## Task

In `leetcode.go`, implement `Subsets(nums []int) [][]int`. It returns every subset of `nums`, including the empty set. For `[1 2]` the result contains `[]`, `[1]`, `[2]` and `[1 2]`.

- The order of the subsets does not matter.
- Each subset must be its own slice. Changing one subset must not change another.
- `nums` has no duplicates.

## Run the tests

```bash
go test ./topics/leetcode/medium/03-lc78-subsets
```

## Hints

- Use recursion with a `start` index. At each level, choose an element `nums[i]` for `i >= start`, add it to the current path, recurse, then remove it again (backtrack).
- Record the current path every time you enter a call. That gives every subset exactly once.
- Think about what happens if you store `path` directly and it is changed later.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The recursion builds subsets by choosing elements in increasing index order, so each subset is produced exactly once.
- `path = append(path, ...)` followed by `path = path[:len(path)-1]` is the backtrack step. The same backing array is reused for every branch.
- **The trap:** if you store `path` itself, every saved subset shares that one array. Later `append`s and overwrites change the values already stored. The result looks like a list of subsets, but the contents are wrong. It is the same aliasing problem as in exercises 09 and 10.
- `slices.Clone(path)` copies the current path, so each stored subset owns its memory.

```go
func Subsets(nums []int) [][]int {
	var result [][]int
	var path []int

	var dfs func(start int)
	dfs = func(start int) {
		result = append(result, slices.Clone(path))
		for i := start; i < len(nums); i++ {
			path = append(path, nums[i])
			dfs(i + 1)
			path = path[:len(path)-1]
		}
	}

	dfs(0)
	return result
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/03-lc78-subsets`.

</details>
