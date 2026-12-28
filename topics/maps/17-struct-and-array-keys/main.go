package main

import "fmt"

type Point struct {
	X, Y int
}

func main() {
	visited := map[Point]bool{}
	visited[Point{1, 2}] = true
	fmt.Println(visited[Point{1, 2}], visited[Point{2, 1}])

	grid := map[[2]int]string{}
	grid[[2]int{0, 0}] = "origin"
	fmt.Println(grid[[2]int{0, 0}], len(grid))
}
