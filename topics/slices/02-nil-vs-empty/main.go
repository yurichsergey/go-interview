package main

import "fmt"

func main() {
	var a []int
	b := []int{}
	c := make([]int, 0)

	fmt.Println(a == nil, b == nil, c == nil)
	fmt.Println(len(a), len(b), len(c))
	fmt.Println(a, b, c)

	a = append(a, 1)
	fmt.Println(a)
}
