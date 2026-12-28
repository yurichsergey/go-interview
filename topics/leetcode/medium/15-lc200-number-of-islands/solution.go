//go:build solution

package exercise

// NumIslands returns the number of islands in grid. Each cell is '1' (land) or '0'
// (water). An island is a group of land cells that touch horizontally or vertically.
// NumIslands does not change grid.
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
