package main

import (
	"fmt"
	"runtime"
)

func main() {
	runtime.GOMAXPROCS(1)

	block := make(chan struct{})
	go func() {
		<-block
	}()

	result := make(chan string)
	go func() {
		result <- "worker ran"
	}()
	fmt.Println(<-result)

	close(block)
}
