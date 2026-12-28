package main

import (
	"fmt"
	"runtime"
)

func main() {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer fmt.Println("deferred call runs")
		runtime.Goexit()
		fmt.Println("never printed")
	}()
	<-done
	fmt.Println("main continues")
}
