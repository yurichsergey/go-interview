package main

import (
	"fmt"
	"sync"
)

func produce(start, n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := range n {
			out <- start + i
		}
	}()
	return out
}

func main() {
	inputs := []<-chan int{produce(0, 3), produce(100, 2)}

	merged := make(chan int)
	var wg sync.WaitGroup
	for _, in := range inputs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for v := range in {
				merged <- v
			}
		}()
	}
	go func() {
		wg.Wait()
		close(merged)
	}()

	sum, count := 0, 0
	for v := range merged {
		sum += v
		count++
	}
	fmt.Println("count:", count)
	fmt.Println("sum:", sum)
}
