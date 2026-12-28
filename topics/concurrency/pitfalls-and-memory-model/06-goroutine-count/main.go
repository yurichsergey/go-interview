package main

import (
	"fmt"
	"runtime"
)

func main() {
	before := runtime.NumGoroutine()
	block := make(chan struct{})
	go func() {
		<-block
	}()
	fmt.Println(before, runtime.NumGoroutine())
}
