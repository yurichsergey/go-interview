package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	wg.Done()

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	wg.Done() // the counter would go below zero
	fmt.Println("not reached")
}
