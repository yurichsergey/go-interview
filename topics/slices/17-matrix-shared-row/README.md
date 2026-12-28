# 17 — Building a 2D slice: the shared-row bug

**Difficulty:** Medium · **Type:** Predict the output, then fix

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/17-matrix-shared-row) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/17-matrix-shared-row/main.go)

## Question

```go
row := make([]int, 3)
grid := make([][]int, 3)
for i := range grid {
	grid[i] = row
}
grid[0][1] = 7
fmt.Println(grid)

fixed := make([][]int, 3)
for i := range fixed {
	fixed[i] = make([]int, 3)
}
fixed[0][1] = 7
fmt.Println(fixed)
```

Predict both printed lines. Why does the first grid change in every row?

Run it: `go run ./topics/slices/17-matrix-shared-row`

<details markdown="1">
<summary>Answer</summary>

```text
[[0 7 0] [0 7 0] [0 7 0]]
[[0 7 0] [0 0 0] [0 0 0]]
```

**Explanation**

- A slice value holds a reference to its array. `grid[i] = row` copies the header, so all three rows point at the same array.
- Writing `grid[0][1]` therefore changes what every row shows.
- The fix is to allocate each row separately with its own `make`, as in the second version.
- For a rectangular grid with one allocation, use a single flat slice and index it as `grid[r*cols+c]`.

</details>
