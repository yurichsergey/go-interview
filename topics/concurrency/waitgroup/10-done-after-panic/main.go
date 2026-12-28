package main

import (
	"fmt"
	"sync"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("worker", id, "recovered:", r)
		}
	}()

	if id == 2 {
		panic("bad input")
	}
	fmt.Println("worker", id, "ok")
}

func main() {
	var wg sync.WaitGroup

	wg.Add(1)
	go worker(2, &wg)
	wg.Wait()
	fmt.Println("all finished")
}
