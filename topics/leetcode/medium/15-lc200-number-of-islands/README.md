# 15 — Number of islands

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/15-lc200-number-of-islands) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/15-lc200-number-of-islands/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/15-lc200-number-of-islands/leetcode_test.go)

## Task

In `leetcode.go`, implement `NumIslands(grid [][]byte) int`. Each cell is `'1'` (land) or `'0'` (water). An island is a group of land cells connected horizontally or vertically. Return how many islands there are. Do not change `grid`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/15-lc200-number-of-islands
```

The tests fail until you implement the function.

## Hints

- Scan every cell. Each time you find unvisited land, you have found a new island, so count it.
- From that cell, visit all the connected land, marking it as visited.
- Keep the visited marks in a separate grid, so the input is not changed.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The scan finds one land cell per island, and the flood fill from that cell marks the whole island as seen. Later cells of the same island are skipped.
- A separate `seen` grid keeps `grid` unchanged, which the spec asks for. Marking the input as water is a common shortcut, but it changes the caller's data.
- Each cell is visited a constant number of times, so the time is O(rows × cols).

```go
func NumIslands(grid [][]byte) int {
	seen := make([][]bool, len(grid))
	for i := range grid {
		seen[i] = make([]bool, len(grid[i]))
	}

	var visit func(r, c int)
	visit = func(r, c int) {
		if r < 0 || r >= len(grid) || c < 0 || c >= len(grid[r]) {
			return
		}
		if grid[r][c] != '1' || seen[r][c] {
			return
		}
		seen[r][c] = true
		visit(r+1, c)
		visit(r-1, c)
		visit(r, c+1)
		visit(r, c-1)
	}

	count := 0
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] == '1' && !seen[r][c] {
				count++
				visit(r, c)
			}
		}
	}
	return count
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/15-lc200-number-of-islands`.

</details>
