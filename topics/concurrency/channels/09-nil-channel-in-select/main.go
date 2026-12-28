package main

import "fmt"

func main() {
	var ch chan int // nil channel

	select {
	case v := <-ch:
		fmt.Println("received", v)
	default:
		fmt.Println("nil channel is never ready")
	}

	ch = make(chan int, 1)
	ch <- 5
	select {
	case v := <-ch:
		fmt.Println("received", v)
	default:
		fmt.Println("not ready")
	}
}
