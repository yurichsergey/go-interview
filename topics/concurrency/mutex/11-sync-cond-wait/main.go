package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	ready := false
	done := make(chan string)

	go func() {
		mu.Lock()
		for !ready {
			cond.Wait()
		}
		mu.Unlock()
		done <- "waiter woke"
	}()

	mu.Lock()
	ready = true
	cond.Signal()
	mu.Unlock()

	fmt.Println(<-done)
}
