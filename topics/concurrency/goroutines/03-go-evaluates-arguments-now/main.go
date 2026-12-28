package main

import (
	"fmt"
	"sync"
)

func show(label string, n int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println(label, n)
}

func main() {
	var wg sync.WaitGroup
	n := 1

	wg.Add(1)
	go show("arg", n, &wg)
	n = 2

	wg.Wait()
	fmt.Println("n is", n)
}
