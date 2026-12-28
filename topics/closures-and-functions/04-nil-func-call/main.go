package main

import "fmt"

func main() {
	var f func(int) int
	fmt.Println(f == nil)

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	fmt.Println(f(1))
	fmt.Println("not reached")
}
