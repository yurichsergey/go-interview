package main

import "fmt"

func main() {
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
}
