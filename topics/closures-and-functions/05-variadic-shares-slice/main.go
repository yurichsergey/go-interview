package main

import "fmt"

func set(xs ...int) {
	xs[0] = 9
}

func main() {
	a := []int{1, 2}
	set(a...)
	fmt.Println(a)

	set(3, 4)
	fmt.Println(a)
}
