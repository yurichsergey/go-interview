package main

import (
	"fmt"
	"runtime"
)

func main() {
	release := make(chan struct{})
	ready := make(chan struct{})

	for range 3 {
		go func() {
			ready <- struct{}{}
			<-release
		}()
	}
	for range 3 {
		<-ready
	}

	fmt.Println("goroutines:", runtime.NumGoroutine())
	close(release)
}
