package main

import "fmt"

func main() {
	s := "go"
	b := s[0]
	fmt.Printf("%T %v %c\n", b, b, b)

	r := []rune(s)[1]
	fmt.Printf("%T %v %c\n", r, r, r)
}
