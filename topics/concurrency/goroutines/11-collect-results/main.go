package main

import (
	"fmt"
	"sync"
)

func main() {
	results := make(chan int, 4)
	var wg sync.WaitGroup

	for _, n := range []int{1, 2, 3, 4} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- n * n
		}()
	}

	wg.Wait()
	close(results)

	sum := 0
	for r := range results {
		sum += r
	}
	fmt.Println("sum of squares:", sum)
}
