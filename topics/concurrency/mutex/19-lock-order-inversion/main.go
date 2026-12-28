package main

import (
	"fmt"
	"sync"
)

func main() {
	var a, b sync.Mutex
	gotA := make(chan struct{})
	gotB := make(chan struct{})

	go func() {
		a.Lock()
		close(gotA)
		<-gotB
		b.Lock()
		fmt.Println("first worker done")
		b.Unlock()
		a.Unlock()
	}()

	go func() {
		b.Lock()
		close(gotB)
		<-gotA
		a.Lock()
		fmt.Println("second worker done")
		a.Unlock()
		b.Unlock()
	}()

	<-gotA
	<-gotB
	fmt.Println("each worker holds one lock")
}
