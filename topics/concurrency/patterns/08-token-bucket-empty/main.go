package main

import "fmt"

func main() {
	tokens := make(chan struct{}, 2)
	tokens <- struct{}{}
	tokens <- struct{}{}

	for i := 1; i <= 3; i++ {
		select {
		case <-tokens:
			fmt.Println("got", i)
		default:
			fmt.Println("no token", i)
		}
	}
}
