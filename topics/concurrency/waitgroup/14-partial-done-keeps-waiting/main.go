package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(3)

	released := make(chan string, 1)
	go func() {
		wg.Wait()
		released <- "released"
	}()

	wg.Done()
	wg.Done()
	select {
	case msg := <-released:
		fmt.Println(msg)
	default:
		fmt.Println("still waiting")
	}

	wg.Done()
	fmt.Println(<-released)
}
