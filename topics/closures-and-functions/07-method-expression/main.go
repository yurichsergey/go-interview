package main

import "fmt"

type Point struct{ X, Y int }

func (p Point) Sum() int { return p.X + p.Y }

func (p *Point) Scale(k int) {
	p.X *= k
	p.Y *= k
}

func main() {
	f := Point.Sum
	fmt.Println(f(Point{2, 3}))

	g := (*Point).Scale
	p := Point{1, 2}
	g(&p, 10)
	fmt.Println(p.Sum())

	fmt.Printf("%T\n", f)
}
