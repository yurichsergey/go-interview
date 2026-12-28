package main

import "fmt"

type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs ...T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	fmt.Println(Sum(1, 2, 3))
	fmt.Println(Sum(0.5, 0.25))
	fmt.Printf("%T\n", Sum[int64](4, 5))
}
