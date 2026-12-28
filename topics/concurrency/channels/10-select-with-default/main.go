package main

import "fmt"

func main() {
	ch := make(chan string, 1)

	for i := range 2 {
		select {
		case ch <- fmt.Sprint("msg", i):
			fmt.Println("sent", i)
		default:
			fmt.Println("buffer full, dropped", i)
		}
	}

	fmt.Println("in buffer:", <-ch)
}
