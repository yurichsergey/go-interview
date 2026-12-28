package main

import (
	"fmt"
	"sync"
)

type Counter struct{ n int }

func (c Counter) Print(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Print sees", c.n)
}

func main() {
	var wg sync.WaitGroup
	c := Counter{n: 1}

	wg.Add(1)
	go c.Print(&wg)
	c.n = 2

	wg.Wait()
	fmt.Println("main sees", c.n)
}
