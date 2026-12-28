package main

import "fmt"

func main() {
	p := new(int)
	fmt.Printf("%T %v\n", p, *p)

	s := make([]int, 2, 5)
	fmt.Printf("%T %v %d %d\n", s, s, len(s), cap(s))

	m := make(map[string]int)
	fmt.Println(m == nil, len(m))

	var nilMap map[string]int
	fmt.Println(nilMap == nil)
}
