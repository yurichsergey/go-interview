package main

import "fmt"

func safeDivide(a, b int, out chan<- string) {
	defer func() {
		if r := recover(); r != nil {
			out <- fmt.Sprint("recovered: ", r)
		}
	}()
	out <- fmt.Sprint("result: ", a/b)
}

func main() {
	out := make(chan string)

	go safeDivide(10, 2, out)
	fmt.Println(<-out)

	go safeDivide(1, 0, out)
	fmt.Println(<-out)
}
