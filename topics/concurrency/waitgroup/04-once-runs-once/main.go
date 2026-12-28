package main

import (
	"fmt"
	"sync"
)

func main() {
	var once sync.Once
	var wg sync.WaitGroup
	calls := 0

	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			once.Do(func() {
				calls++
				fmt.Println("initialized")
			})
		}()
	}

	wg.Wait()
	fmt.Println("calls:", calls)
}
