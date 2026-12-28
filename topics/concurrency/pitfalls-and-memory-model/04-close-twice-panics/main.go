package main

import "fmt"

func main() {
	defer func() {
		fmt.Println("recovered:", recover())
	}()

	ch := make(chan int)
	close(ch)
	close(ch)
	fmt.Println("not reached")
}
