package main

import "fmt"

func main() {
	a := []int{1, 2, 3}
	b := append(a, 4)
	b[0] = 9
	fmt.Println(a, b)

	c := make([]int, 2, 4)
	d := append(c, 7)
	d[0] = 8
	fmt.Println(c, d)
}
