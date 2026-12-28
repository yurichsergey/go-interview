package main

import "fmt"

func main() {
	a := make([]int, 3, 10)
	b := append(a, 4)
	c := append(a, 5)

	fmt.Println(len(a), len(b), len(c))
	fmt.Println(b[3], c[3])
}
