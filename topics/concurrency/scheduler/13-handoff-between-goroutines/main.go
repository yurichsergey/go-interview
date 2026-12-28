package main

import "fmt"

func main() {
	ping := make(chan int)
	pong := make(chan int)

	go func() {
		for v := range ping {
			fmt.Println("pong receives", v)
			pong <- v + 1
		}
		close(pong)
	}()

	for _, i := range []int{0, 2} {
		fmt.Println("ping sends", i)
		ping <- i
		fmt.Println("ping gets", <-pong)
	}
	close(ping)

	_, ok := <-pong
	fmt.Println("pong open:", ok)
}
