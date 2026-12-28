package main

import (
	"fmt"
	"sync"
)

func main() {
	results := make(chan string, 3)
	var outer sync.WaitGroup

	outer.Add(1)
	go func() {
		defer outer.Done()
		results <- "outer"

		var inner sync.WaitGroup
		inner.Add(1)
		go func() {
			defer inner.Done()
			results <- "inner"
		}()
		inner.Wait()

		results <- "outer again"
	}()

	outer.Wait()
	close(results)
	for r := range results {
		fmt.Println(r)
	}
}
