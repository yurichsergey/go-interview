package main

import (
	"fmt"
	"sync"
)

func task(wg *sync.WaitGroup) {
	defer wg.Done()
	defer fmt.Println("deferred 1")
	defer fmt.Println("deferred 2")
	fmt.Println("working")
}

func main() {
	var wg sync.WaitGroup

	wg.Add(1)
	go task(&wg)
	wg.Wait()

	fmt.Println("all done")
}
