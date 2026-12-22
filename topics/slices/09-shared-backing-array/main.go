package main

import "fmt"

func main() {
	original := []int{1, 2, 3, 4, 5}
	part := original[1:3]

	part[0] = 99
	fmt.Println("original:", original)
	fmt.Println("part:    ", part)

	original[2] = 42
	fmt.Println("part after changing original:", part)
}
