package main

import "fmt"

type Point struct {
	X, Y  int
	Label string
	Tags  []string
}

func main() {
	var p Point
	fmt.Println(p)
	fmt.Printf("%+v\n", p)
	fmt.Println(p.Tags == nil, p.Label == "")
}
