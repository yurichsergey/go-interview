package main

import "fmt"

func main() {
	var in chan int
	out := make(chan int, 1)
	out <- 7

	select {
	case v := <-in:
		fmt.Println("in", v)
	case v := <-out:
		fmt.Println("out", v)
	}
}
