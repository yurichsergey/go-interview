package main

import "fmt"

func sum(n int) int {
	if n == 0 {
		return 0
	}
	return n + sum(n-1)
}

func main() {
	result := make(chan int)
	go func() {
		result <- sum(100000)
	}()
	fmt.Println(<-result)
}
