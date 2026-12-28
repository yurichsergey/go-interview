package main

import "fmt"

func Contains[T comparable](xs []T, v T) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(Contains([]any{1, "a", 2.5}, any("a")))

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	fmt.Println(Contains([]any{[]int{1}}, any([]int{1})))
	fmt.Println("not reached")
}
