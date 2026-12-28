package main

import "fmt"

func double() (n int) {
	defer func() { n *= 2 }()
	n = 5
	return n + 1
}

func plain() int {
	x := 5
	defer func() { x *= 2 }()
	return x + 1
}

func main() {
	fmt.Println("named", double())
	fmt.Println("unnamed", plain())
}
