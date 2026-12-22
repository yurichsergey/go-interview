package main

import "fmt"

func main() {
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, 3)

	n := copy(dst, src)
	fmt.Println(n, dst)

	s := []int{1, 2, 3, 4, 5}
	m := copy(s[1:], s)
	fmt.Println(m, s)

	t := []int{1, 2, 3, 4, 5}
	copy(t, t[2:])
	fmt.Println(t)
}
