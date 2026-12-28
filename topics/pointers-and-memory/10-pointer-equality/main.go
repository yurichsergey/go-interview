package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	a := Point{1, 2}
	b := Point{1, 2}
	pa, pb := &a, &b
	fmt.Println(a == b, pa == pb, *pa == *pb)

	pc := pa
	fmt.Println(pc == pa)

	p2 := &Point{1, 2}
	p3 := &Point{1, 2}
	fmt.Println(p2 == p3, *p2 == *p3)
}
