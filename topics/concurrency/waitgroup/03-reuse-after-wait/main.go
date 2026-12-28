package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var wg sync.WaitGroup
	var total atomic.Int64

	for round := 1; round <= 2; round++ {
		for i := range 3 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				total.Add(int64(round*10 + i))
			}()
		}
		wg.Wait()
		fmt.Println("after round", round, "total", total.Load())
	}
}
