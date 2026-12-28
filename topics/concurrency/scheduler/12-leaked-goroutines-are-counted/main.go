package main

import (
	"fmt"
	"runtime"
)

func leak(ch chan<- int) {
	go func() {
		ch <- 1
	}()
}

func main() {
	ch := make(chan int)
	for range 2 {
		leak(ch)
	}

	for runtime.NumGoroutine() < 3 {
		runtime.Gosched()
	}
	fmt.Println("goroutines:", runtime.NumGoroutine())
}
