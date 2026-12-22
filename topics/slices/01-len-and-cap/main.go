package main

import "fmt"

func main() {
	s := make([]int, 3, 10)
	fmt.Println(len(s), cap(s))

	s = append(s, 1)
	fmt.Println(len(s), cap(s), s)
}
