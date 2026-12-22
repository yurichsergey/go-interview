package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4, 5}
	head := s[:2]

	head = append(head, 100)
	fmt.Println("head:", head)
	fmt.Println("s:   ", s)

	head = append(head, 200, 300, 400)
	fmt.Println("head:", head)
	fmt.Println("s:   ", s)
}
