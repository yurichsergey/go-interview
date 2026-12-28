package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var work sync.WaitGroup
	var waiters sync.WaitGroup
	var released atomic.Int32

	work.Add(1)
	for range 3 {
		waiters.Add(1)
		go func() {
			defer waiters.Done()
			work.Wait()
			released.Add(1)
		}()
	}

	work.Done()
	waiters.Wait()
	fmt.Println("released:", released.Load())
}
