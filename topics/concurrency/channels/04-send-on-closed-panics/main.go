package main

import "fmt"

func trySend(ch chan<- int, v int) (err any) {
	defer func() {
		err = recover()
	}()
	ch <- v
	return nil
}

func main() {
	ch := make(chan int, 1)
	fmt.Println("first:", trySend(ch, 1))

	close(ch)
	fmt.Println("second:", trySend(ch, 2))
}
