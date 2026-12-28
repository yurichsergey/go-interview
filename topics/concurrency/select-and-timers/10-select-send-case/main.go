package main

import "fmt"

func main() {
	out := make(chan int, 1)

	select {
	case out <- 1:
		fmt.Println("sent")
	default:
		fmt.Println("full")
	}

	select {
	case out <- 2:
		fmt.Println("sent")
	default:
		fmt.Println("full")
	}
}
