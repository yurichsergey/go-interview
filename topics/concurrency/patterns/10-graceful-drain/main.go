package main

import (
	"fmt"
	"sync"
)

func main() {
	jobs := make(chan string, 2)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := range jobs {
			fmt.Println("done", j)
		}
	}()

	jobs <- "a"
	jobs <- "b"
	close(jobs)
	wg.Wait()
	fmt.Println("all workers stopped")
}
