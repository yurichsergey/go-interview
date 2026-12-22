package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4, 5}

	a := s[1:3]
	a = append(a, 99)
	fmt.Println("s after appending to a:", s)

	b := s[1:3:3]
	b = append(b, 77)
	fmt.Println("s after appending to b:", s)
	fmt.Println("b:", b, "cap(b) =", cap(b))
}
