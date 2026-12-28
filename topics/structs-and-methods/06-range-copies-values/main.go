package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	pts := []Point{{1, 2}, {3, 4}}

	for _, p := range pts {
		p.X *= 10
	}
	fmt.Println(pts)

	for i := range pts {
		pts[i].X *= 10
	}
	fmt.Println(pts)
}
