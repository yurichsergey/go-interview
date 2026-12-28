package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
		}()
	}
	wg.Wait()

	for runtime.NumGoroutine() > 1 {
		runtime.Gosched()
	}
	fmt.Println("all exited")
}
