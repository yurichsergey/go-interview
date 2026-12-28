package main

import "fmt"

func Zero[T any]() T {
	var zero T
	return zero
}

func main() {
	fmt.Printf("%q\n", Zero[string]())
	fmt.Println(Zero[int](), Zero[bool]())
	fmt.Println(Zero[*int]() == nil)
	fmt.Println(Zero[[]int]() == nil)
}
