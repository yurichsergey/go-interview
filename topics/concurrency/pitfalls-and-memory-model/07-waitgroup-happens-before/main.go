package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	result := 0

	wg.Add(1)
	go func() {
		defer wg.Done()
		result = 42
	}()

	wg.Wait()
	fmt.Println(result)
}
