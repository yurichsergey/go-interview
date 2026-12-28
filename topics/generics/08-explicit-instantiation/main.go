package main

import "fmt"

func Max[T int | float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println(Max(3, 7))
	fmt.Println(Max[float64](3, 2.5))
	fmt.Printf("%T\n", Max[float64](1, 2))
}
