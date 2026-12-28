package main

import "fmt"

func main() {
	ch := make(chan int, 2)
	ch <- 7
	close(ch)

	v1, ok1 := <-ch
	fmt.Println(v1, ok1)

	v2, ok2 := <-ch
	fmt.Println(v2, ok2)
}
