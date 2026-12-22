package main

import "fmt"

func main() {
	s := []int{0, 1, 2, 3, 4, 5, 6, 7}

	a := s[2:5]
	fmt.Println(a, len(a), cap(a))

	b := s[:3]
	fmt.Println(b, len(b), cap(b))

	c := s[4:]
	fmt.Println(c, len(c), cap(c))

	d := a[1:4]
	fmt.Println(d, len(d), cap(d))
}
