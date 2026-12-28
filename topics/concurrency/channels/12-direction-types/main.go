package main

import "fmt"

func send(ch chan<- int, v int) {
	ch <- v
}

func recv(ch <-chan int) int {
	return <-ch
}

func main() {
	ch := make(chan int, 1)
	send(ch, 42)
	fmt.Println(recv(ch))

	var ro <-chan int = ch
	var so chan<- int = ch
	fmt.Printf("%T %T %T\n", ch, ro, so)
}
