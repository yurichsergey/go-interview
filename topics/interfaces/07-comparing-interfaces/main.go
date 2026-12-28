package main

import "fmt"

func main() {
	var a, b any = 1, 1
	fmt.Println(a == b)

	var c any = int64(1)
	fmt.Println(a == c)

	var d any = "1"
	fmt.Println(a == d)

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	var s1, s2 any = []int{1}, []int{1}
	fmt.Println(s1 == s2)
	fmt.Println("not reached")
}
